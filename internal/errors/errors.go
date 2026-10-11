package errors

type Code string

const (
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
