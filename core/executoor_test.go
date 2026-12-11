package core_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	core "github.com/IvanFaja/cuddly-lamp"
	"github.com/stretchr/testify/require"
)

func TestBindValues(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple binding",
			input: "GET {{server}}/api/v1?a={{id}}",
			want:  "GET server/api/v1?a=id",
		},
		{
			name:  "No binding",
			input: "GET server/api/v1?a=id",
			want:  "GET server/api/v1?a=id",
		},
		{
			name:  "No binding at end",
			input: "GET {{server}}/{{api}}/{{v1}}?{{a}}=100",
			want:  "GET server/api/v1?a=100",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := core.BindPlaceHolders(test.input, func(name string) (string, bool) { return name, true })
			require.NoError(t, err)
			require.Equal(t, test.want, value)

		})
	}

}

func TestBindValuesWithPlaceholders(t *testing.T) {
	input := "say: {{k1}}"
	want := "say: hello world !"
	props := map[string]string{
		"k1": "hello {{k5}} {{k3}}",
		"k2": "world",
		"k3": "!",
		"k5": "{{a1}}",
		"a1": "{{a2}}",
		"a2": "{{a3}}",
		"a3": "{{a4}}",
		"a4": "{{a5}}",
		"a5": "{{a6}}",
		"a6": "{{k2}}",
	}

	value, err := core.BindPlaceHolders(input, func(name string) (string, bool) {
		a, ok := props[name]
		return a, ok
	})
	require.NoError(t, err)
	require.Equal(t, want, value)
}

func TestBindValuesWithCircularPlaceholders(t *testing.T) {
	input := "say: {{k1}}"

	props := map[string]string{
		"k1": "{{k1}}",
	}

	_, err := core.BindPlaceHolders(input, func(name string) (string, bool) {
		a, ok := props[name]
		return a, ok
	})
	require.Error(t, err)
}

func buildDummyResponse(url string, method string, body []byte) ([]byte, error) {
	obj := make(map[string]string)
	json.Unmarshal(body, obj)
	r, err := json.Marshal(map[string]any{
		"url":    url,
		"method": method,
		"boby":   body,
	})
	return r, err
}
func TestRequestExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		r, err := buildDummyResponse(
			req.URL.String(),
			req.Method,
			body,
		)
		require.NoError(t, err)
		rw.Write(r)
	}))
	// Close the server when test finishes
	defer server.Close()
	props := map[string]string{
		"server": server.URL,
	}
	client := &http.Client{}
	req := core.NewRequestDefinition("", "GET", "{{server}}/v1/user/1")
	result, err := core.ExecuteWithProps(req,
		client, 1*time.Second,
		func(name string) (string, bool) {
			v, ok := props[name]
			return v, ok
		},
	)
	require.NoError(t, err)
	require.Equal(t, result.Status, 200)
	b, err := buildDummyResponse("/v1/user/1", "GET", []byte{})
	require.NoError(t, err)
	var body, expected_body map[string]any

	err = json.Unmarshal(result.Data, &body)
	require.NoError(t, err)
	err = json.Unmarshal(b, &expected_body)
	require.NoError(t, err)
	require.Equal(t, body, expected_body)
}
