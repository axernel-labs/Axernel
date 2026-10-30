package bifrost

import (
	"errors"
	"fmt"
	"net/http"
)

type APIError struct {
	Method     string
	Path       string
	StatusCode int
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

func IsNotFound(err error) bool {
	return hasStatusCode(err, http.StatusNotFound)
}

func IsAlreadyExists(err error) bool {
	return hasStatusCode(err, http.StatusConflict)
}

func hasStatusCode(err error, statusCode int) bool {
	var apiError *APIError
	return errors.As(err, &apiError) && apiError.StatusCode == statusCode
}
