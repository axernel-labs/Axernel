package errors

import "fmt"

const CodeFileTooLarge Code = "file_too_large"

func FileTooLarge(maxBytes int64) *Error {
	return &Error{
		Code: CodeFileTooLarge,
		Message: fmt.Sprintf(
			"File exceeds the maximum size of %d bytes.",
			maxBytes,
		),
	}
}
