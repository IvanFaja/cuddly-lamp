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
		{name: "simple definitions",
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
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scanner := core.NewScanner()
			lines := strings.Split(test.input, "\n")
			for _, line := range lines {
				scanner, err := scanner.Next(line)
				require.NoError(t, err)
				require.False(t, scanner.IsCommandComplete(false))

			}
			require.True(t, scanner.IsCommandComplete(true))
			assert.EqualValues(t, test.want, Value(scanner.Data()))
		})
	}
}
