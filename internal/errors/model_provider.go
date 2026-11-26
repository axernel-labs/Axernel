package errors

import "fmt"

const (
	CodeModelProviderInUse   Code = "model_provider_in_use"
	CodeModelProviderRetired Code = "model_provider_retired"
)

func ModelProviderInUse(providerID string) *Error {
	return &Error{
		Code:    CodeModelProviderInUse,
		Message: fmt.Sprintf("Model provider %q is used by an unfinished run.", providerID),
	}
}

func ModelProviderRetired(providerID string) *Error {
	return &Error{
		Code:    CodeModelProviderRetired,
		Message: fmt.Sprintf("Model provider %q was retired.", providerID),
	}
}
