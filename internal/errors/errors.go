package errors

import "errors"

type Code string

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

func IsCode(err error, code Code) bool {
	var applicationError *Error
	return errors.As(err, &applicationError) && applicationError.Code == code
}
