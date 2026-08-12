package functions

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"
)

type MakeRequestParams struct {
	Method  string
	URL     string
	Body    string
	Headers map[string]string
}

// RequestMetric contains the measurements collected for one HTTP request.
type RequestMetric struct {
	Timestamp  int
	Url        string
	Method     string
	StatusCode int
	Latency    time.Duration
	TTFB       time.Duration // Time until the response headers arrive.
	BytesOut   int
	BytesIn    int
	Error      string
}

// MakeRequest executes one HTTP request and records its latency, time to first
// byte, response status, and response-body size.
func MakeRequest(ctx context.Context, client *http.Client, params MakeRequestParams) (*RequestMetric, error) {
	req, _ := http.NewRequestWithContext(ctx, params.Method, params.URL, bytes.NewReader([]byte(params.Body)))

	for key, value := range params.Headers {
		req.Header.Set(key, value)
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	ttfb := time.Since(start)
	bytesRead, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return nil, err
	}

	totalTime := time.Since(start)

	return &RequestMetric{
		StatusCode: resp.StatusCode,
		Latency:    totalTime,
		TTFB:       ttfb,
		BytesIn:    int(bytesRead),
	}, nil
}
