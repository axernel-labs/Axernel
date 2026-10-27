package errors

import "errors"

type Code string

const (
	CodeUnauthenticated           Code = "unauthenticated"
	CodeForbidden                 Code = "forbidden"
	CodeInvalidRequest            Code = "invalid_request"
	CodeNotFound                  Code = "not_found"
	CodeAlreadyExists             Code = "already_exists"
	CodeReferencedResourceMissing Code = "referenced_resource_missing"
	CodeInvalidConfiguration      Code = "invalid_configuration"
	CodeInternal                  Code = "internal_error"
)

type Error struct {
	Code    Code
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func IsNotFound(err error) bool {
	var applicationError *Error
	return errors.As(err, &applicationError) && applicationError.Code == CodeNotFound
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
