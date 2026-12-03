package errors

import "fmt"

const (
	CodeUnauthenticated           Code = "unauthenticated"
	CodeForbidden                 Code = "forbidden"
	CodeInvalidRequest            Code = "invalid_request"
	CodeNotFound                  Code = "not_found"
	CodeAlreadyExists             Code = "already_exists"
	CodeConflict                  Code = "conflict"
	CodeReferencedResourceMissing Code = "referenced_resource_missing"
	CodeInvalidConfiguration      Code = "invalid_configuration"
	CodeRequestTooLarge           Code = "request_too_large"
	CodeDatabaseUnavailable       Code = "database_unavailable"
	CodeInternal                  Code = "internal_error"
)

func IsNotFound(err error) bool {
	return IsCode(err, CodeNotFound)
}

func Internal(message string, cause error) *Error {
	return &Error{
		Code:    CodeInternal,
		Message: message,
		Cause:   cause,
	}
}

func NotFound(message string) *Error {
	return &Error{
		Code:    CodeNotFound,
		Message: message,
	}
}

func WithNotFoundMessage(err error, message string) error {
	if IsNotFound(err) {
		return &Error{Code: CodeNotFound, Message: message, Cause: err}
	}
	return err
}

func InvalidRequest(message string) *Error {
	return &Error{
		Code:    CodeInvalidRequest,
		Message: message,
	}
}

func Unauthenticated(message string) *Error {
	return &Error{
		Code:    CodeUnauthenticated,
		Message: message,
	}
}

func Forbidden(message string) *Error {
	return &Error{
		Code:    CodeForbidden,
		Message: message,
	}
}

func Conflict(resource, id string) *Error {
	return &Error{
		Code: CodeConflict,
		Message: fmt.Sprintf(
			"Operation cannot be fulfilled on %s %q: it has been modified; "+
				"apply your changes to the latest version and try again.",
			resource, id,
		),
	}
}

func AlreadyExists(resource, name string) *Error {
	return &Error{
		Code:    CodeAlreadyExists,
		Message: fmt.Sprintf("%s %q already exists.", resource, name),
	}
}

func RequestTooLarge(limitBytes int64) *Error {
	return &Error{
		Code:    CodeRequestTooLarge,
		Message: fmt.Sprintf("Request body exceeds %d bytes.", limitBytes),
	}
}

func DatabaseUnavailable(cause error) *Error {
	return &Error{
		Code:    CodeDatabaseUnavailable,
		Message: "Database is unreachable.",
		Cause:   cause,
	}
}
