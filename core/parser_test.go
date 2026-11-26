package core_test

import (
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

func Value(b core.RequestDefinition) Result {
	body := b.Body()
	return Result{Title: b.Title, Method: b.Method, Url: b.Url, Headers: b.Headers, Body: body}
}

func Map[T any, U any](input []T, transform func(T) U) []U {
	result := make([]U, len(input))
	for i, v := range input {
		result[i] = transform(v)
	}
	return result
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
			lines := test.input
			result, err := scanner.Load(lines)
			require.NoError(t, err)
			assert.Len(t, result, 1)
			assert.EqualValues(t, test.want, Value(result[0]))
		})
	}
}

func TestParseMultipleRequestData(t *testing.T) {
	input := `
@server=http://localhost?a=5
### PUT0
# this is a comment
PUT http://home/index.html
Content-Type: application/json
Authorization: password_token

{
	"message":"hello!"
}

# some empty lines

### GET0
# this is a comment
GET http://home/index.html
Authorization: password_token

### GET1
# this is a comment
GET http://home/v1
Authorization: password_token

### POST0
# this is a comment
POST http://home/v1
# another comment
Content-Type: application/json
# more comments
Authorization: password_token
# comment hi

{
	
	"message":"hello!"

}
# comment hi
# comment hi
# comment hi
# comment hi


`
	expected_data := []Result{
		{Title: "PUT0",
			Method: "PUT",
			Url:    "http://home/index.html",
			Headers: map[string]string{
				"Content-Type":  "application/json",
				"Authorization": "password_token",
			},
			Body: []byte("{\"message\":\"hello!\"}"),
		},
		{Title: "GET0",
			Method: "GET",
			Url:    "http://home/index.html",
			Headers: map[string]string{
				"Authorization": "password_token",
			},
			Body: []byte(""),
		},
		{Title: "GET1",
			Method: "GET",
			Url:    "http://home/v1",
			Headers: map[string]string{
				"Authorization": "password_token",
			},
			Body: []byte(""),
		},
		{Title: "POST0",
			Method: "POST",
			Url:    "http://home/v1",
			Headers: map[string]string{
				"Content-Type":  "application/json",
				"Authorization": "password_token",
			},
			Body: []byte("{\"message\":\"hello!\"}"),
		},
	}
	scanner := core.NewScanner()

	result, err := scanner.Load(input)
	require.NoError(t, err)
	require.ElementsMatch(t, expected_data, Map(result, Value))
	require.EqualValues(t, scanner.Variables, map[string]string{"server": "http://localhost?a=5"})
}
