package core

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Response struct {
	Status  int
	Headers map[string]string
	Data    []byte
}
type Placeholder struct {
	Raw   string
	Expr  string
	Start int
	End   int
}

type PropertiesSource func(name string) (string, bool)

func Execute(reqSpec RequestDefinition, client *http.Client, timeout time.Duration) (Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var bodyReader io.Reader
	if reqSpec.memBuffer.Len() > 0 {
		bodyReader = reqSpec.memBuffer
	}
	httpReq, err := http.NewRequestWithContext(ctx, reqSpec.Method, reqSpec.Url, bodyReader)
	if err != nil {
		return Response{}, err
	}

	for k, v := range reqSpec.Headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}
	headers := make(map[string]string, len(resp.Header)+1)
	headers["Status"] = resp.Status
	for k, vals := range resp.Header {
		headers[k] = strings.Join(vals, ", ")
	}

	return Response{
		Status:  resp.StatusCode,
		Headers: headers,
		Data:    data,
	}, nil

}

func ExecuteWithProps(reqSpec RequestDefinition, client *http.Client, timeout time.Duration, properties PropertiesSource) (Response, error) {
	url, err := BindPlaceHolders(reqSpec.Url, properties)
	if err != nil {
		return Response{}, err
	}
	header := make(map[string]string, len(reqSpec.Headers))
	for key, value := range reqSpec.Headers {
		val, err := BindPlaceHolders(value, properties)
		if err != nil {
			return Response{}, err
		}
		header[key] = val
	}
	return Execute(RequestDefinition{Url: url, Headers: header, memBuffer: reqSpec.memBuffer, Title: reqSpec.Title, Method: reqSpec.Method}, client, timeout)
}

func FindPlaceholders(input string) ([]Placeholder, error) {
	var out []Placeholder
	n := len(input)
	for i := 0; i < n; {
		// Allow backslash escape: \{{ -> literal {{
		if input[i] == '\\' && i+2 < n && input[i+1] == '{' && input[i+2] == '{' {
			i += 3
			continue
		}
		closed := false
		if strings.HasPrefix(input[i:], "{{") {
			startExpr := i + 2
			j := strings.Index(input[startExpr:], "}}")
			if j < 0 {
				return nil, fmt.Errorf("unclosed placeholder starting at byte %d", i)
			}
			endExpr := startExpr + j
			expr := strings.TrimSpace(input[startExpr:endExpr])
			if expr == "" {
				return nil, fmt.Errorf("empty placeholder at byte %d", i)
			}
			closed = true
			out = append(out, Placeholder{
				Raw:   input[i : endExpr+2],
				Expr:  expr,
				Start: i,
				End:   endExpr + 2,
			})
			if !closed {
				return nil, fmt.Errorf("unclosed placeholder starting at byte %d", i)
			}
			i += j + 2
		} else {
			i++
		}
	}
	return out, nil
}

func BindPlaceHolders(data string, values PropertiesSource) (string, error) {
	return bindPlaceHoldersLoop(data, values, 0)
}

func bindPlaceHoldersLoop(data string, values PropertiesSource, loop int) (string, error) {
	if loop > 200 {
		return "", fmt.Errorf("circular property definition")
	}
	placeHolders, err := FindPlaceholders(data)
	if err != nil {
		return "", err
	}
	if len(placeHolders) == 0 {
		return data, nil
	}
	var b strings.Builder
	last_index := 0
	for _, p := range placeHolders {
		value, ok := values(p.Expr)

		if !ok {
			return "", fmt.Errorf("No value found for %s", p.Expr)
		}
		if strings.Contains(value, "{{") {
			unwrappedValue, err := bindPlaceHoldersLoop(value, values, loop+1)
			if err != nil {
				return "", err
			}
			value = unwrappedValue

		}
		b.WriteString(data[last_index:p.Start])
		b.WriteString(value)
		last_index = p.End

	}
	if last_index < len(data) {
		b.WriteString(data[last_index:])
	}
	return b.String(), nil
}
