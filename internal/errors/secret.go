package errors

import "fmt"

const CodeSecretInUse Code = "secret_in_use"

func SecretInUse(secretID string) *Error {
	return &Error{
		Code: CodeSecretInUse,
		Message: fmt.Sprintf(
			"Secret %q is bound by an agent or an open session. Remove the binding or close the session first.",
			secretID,
		),
	}
}
