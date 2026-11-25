package core

import (
	"context"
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
