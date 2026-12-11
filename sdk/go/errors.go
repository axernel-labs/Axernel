package axernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	api "github.com/axernel-labs/axernel/apis/backend"
)

// ErrNotFound matches a Find that found nothing, and any request the server answered with 404.
var ErrNotFound = errors.New("not found")

type Error struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *Error) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Is(target error) bool {
	return target == ErrNotFound && e.StatusCode == http.StatusNotFound
}

func responseError(response *http.Response, err error) error {
	var generated *api.GenericOpenAPIError
	if response == nil || response.StatusCode < http.StatusBadRequest || !errors.As(err, &generated) {
		return err
	}

	failure, ok := generated.Model().(api.APIError)
	if !ok && json.Unmarshal(generated.Body(), &failure) != nil {
		return &Error{StatusCode: response.StatusCode, Message: http.StatusText(response.StatusCode)}
	}
	return &Error{StatusCode: response.StatusCode, Code: failure.Code, Message: failure.Message}
}

func readError(response *http.Response) error {
	var failure api.APIError
	if err := json.NewDecoder(response.Body).Decode(&failure); err != nil {
		return &Error{StatusCode: response.StatusCode, Message: http.StatusText(response.StatusCode)}
	}
	return &Error{StatusCode: response.StatusCode, Code: failure.Code, Message: failure.Message}
}
