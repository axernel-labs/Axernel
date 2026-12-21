package bifrost

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxAPIErrorResponseBytes = 64 * 1024

type APIError struct {
	Method          string
	Path            string
	StatusCode      int
	upstreamMessage string
}

func (e *APIError) Error() string {
	return fmt.Sprintf(
		"bifrost %s %s returned %d %s",
		e.Method,
		e.Path,
		e.StatusCode,
		http.StatusText(e.StatusCode),
	)
}

func (e *APIError) UpstreamMessage() string {
	return e.upstreamMessage
}

func IsNotFound(err error) bool {
	return hasStatusCode(err, http.StatusNotFound)
}

func IsAlreadyExists(err error) bool {
	return hasStatusCode(err, http.StatusConflict)
}

func IsRejected(err error) bool {
	return hasStatusCode(err, http.StatusBadRequest) || hasStatusCode(err, http.StatusUnprocessableEntity)
}

// Bifrost reports a refused private address only in its message.
func IsPrivateAddressBlocked(err error) bool {
	var apiError *APIError
	return errors.As(err, &apiError) &&
		strings.Contains(apiError.upstreamMessage, "blocked connection to non-public address")
}

func IsServerError(err error) bool {
	var apiError *APIError
	return errors.As(err, &apiError) && apiError.StatusCode >= http.StatusInternalServerError
}

func hasStatusCode(err error, statusCode int) bool {
	var apiError *APIError
	return errors.As(err, &apiError) && apiError.StatusCode == statusCode
}

func decodeAPIError(method string, path string, response *http.Response) *APIError {
	apiError := &APIError{
		Method:     method,
		Path:       path,
		StatusCode: response.StatusCode,
	}
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxAPIErrorResponseBytes)).Decode(&body); err == nil {
		apiError.upstreamMessage = body.Error.Message
	}
	return apiError
}
