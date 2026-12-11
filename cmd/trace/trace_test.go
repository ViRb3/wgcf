package trace

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type traceTransport func(*http.Request) (*http.Response, error)

func (transport traceTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestTraceRejectsHTTPError(t *testing.T) {
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = traceTransport(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			Status:     "503 Service Unavailable",
			StatusCode: http.StatusServiceUnavailable,
			Body:       io.NopCloser(strings.NewReader("service unavailable")),
		}, nil
	})

	if err := trace(); err == nil || !strings.Contains(err.Error(), "503 Service Unavailable") {
		t.Fatalf("trace() error = %v, want HTTP 503 Service Unavailable", err)
	}
}
