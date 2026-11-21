package core_test

import (
	"bytes"
	"io"
	"maps"
	"strings"
	"testing"

	core "github.com/IvanFaja/cuddly-lamp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type Result struct {
	Title   string
	Method  string
	Url     string
	Headers map[string]string
	Body    []byte
}

func (p Result) Equal(b core.RequestDefinition) bool {
	if p.Title != b.Title || p.Method != b.Method || p.Url != b.Url || !maps.Equal(p.Headers, b.Headers) {
		return false
	}
	b.Flush()
	body, _ := io.ReadAll(b.Sink())
	return bytes.Equal(body, p.Body)
}

func Value(b core.RequestDefinition) Result {
	b.Flush()
	body, _ := io.ReadAll(b.Sink())
	return Result{Title: b.Title, Method: b.Method, Url: b.Url, Headers: b.Headers, Body: body}
}

func TestParseSingleRequest(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Result
	}{
		{name: "simple GET",
			input: `
		### Dummy GET
		GET http://home/index.html
		`,
			want: Result{Title: "Dummy GET",
				Method:  "GET",
				Url:     "http://home/index.html",
				Headers: map[string]string{},
				Body:    []byte{},
			},
		},
		{name: "simple POST with headers",
			input: `
		### Dummy POST
		POST http://home/index.html
		Content-Type: application/json

	{
		"message":"hello!"
	}
		`,
			want: Result{Title: "Dummy POST",
				Method:  "POST",
				Url:     "http://home/index.html",
				Headers: map[string]string{"Content-Type": "application/json"},
				Body:    []byte("{\"message\":\"hello!\"}"),
			},
		},
		{name: "simple PUT with headers and comments",
			input: `
		### Dummy PUT
		# this is a comment
		PUT http://home/index.html
		Content-Type: application/json
		Authorization: password_token

	{
		"message":"hello!"
	}
		`,
			want: Result{Title: "Dummy PUT",
				Method: "PUT",
				Url:    "http://home/index.html",
				Headers: map[string]string{
					"Content-Type":  "application/json",
					"Authorization": "password_token",
				},
				Body: []byte("{\"message\":\"hello!\"}"),
			},
		},
		{name: "POST with no body and many comments",
			input: `
		### No body POST
# comment 1
		POST http://home/index.html
# comment 2
		Authorization: password_token
# comment 3
# comment 4

		`,
			want: Result{Title: "No body POST",
				Method:  "POST",
				Url:     "http://home/index.html",
				Headers: map[string]string{"Authorization": "password_token"},
				Body:    []byte(""),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scanner := core.NewScanner()
			lines := strings.Split(test.input, "\n")
			for n, line := range lines {
				scanner, err := scanner.Next(line)
				require.NoErrorf(t, err, "line: %d", n)
				require.Falsef(t, scanner.IsCommandComplete(false), "line: %d", n)

			}
			require.True(t, scanner.IsCommandComplete(true))
			assert.EqualValues(t, test.want, Value(scanner.Data()))
		})
	}
}
