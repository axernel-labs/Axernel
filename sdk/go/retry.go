package axernel

import (
	"context"
	"net/http"
	"time"
)

const (
	defaultMaxRetries    = 2
	firstRetryDelay      = 500 * time.Millisecond
	idempotencyKeyHeader = "Idempotency-Key"
)

type retryTransport struct {
	next       http.RoundTripper
	maxRetries int
}

func (t *retryTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if !repeatable(request) {
		return t.next.RoundTrip(request)
	}

	attemptRequest := request
	delay := firstRetryDelay

	for attempt := 0; ; attempt++ {
		response, err := t.next.RoundTrip(attemptRequest)
		if attempt == t.maxRetries || !temporaryFailure(response, err) {
			return response, err
		}

		if response != nil {
			_ = response.Body.Close()
		}
		if err := pause(request.Context(), delay); err != nil {
			return nil, err
		}

		attemptRequest, err = copyRequest(request)
		if err != nil {
			return nil, err
		}
		delay *= 2
	}
}

func repeatable(request *http.Request) bool {
	if request.Header.Get("Accept") == eventStreamMediaType {
		return false // The events loop reconnects by itself, after checking the run.
	}
	bodyCanBeResent := request.Body == nil || request.GetBody != nil
	return bodyCanBeResent && (request.Method == http.MethodGet || request.Header.Get(idempotencyKeyHeader) != "")
}

func copyRequest(request *http.Request) (*http.Request, error) {
	clone := request.Clone(request.Context())
	if request.GetBody == nil {
		return clone, nil
	}
	body, err := request.GetBody()
	if err != nil {
		return nil, err
	}
	clone.Body = body
	return clone, nil
}

func temporaryFailure(response *http.Response, err error) bool {
	return err != nil || temporaryStatus(response.StatusCode)
}

func temporaryStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func pause(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}
