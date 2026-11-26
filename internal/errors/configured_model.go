package errors

import "fmt"

const (
	CodeConfiguredModelInUse   Code = "configured_model_in_use"
	CodeConfiguredModelRetired Code = "configured_model_retired"
)

func ConfiguredModelInUse(modelID string) *Error {
	return &Error{
		Code:    CodeConfiguredModelInUse,
		Message: fmt.Sprintf("Configured model %q is used by an unfinished run.", modelID),
	}
}

func ConfiguredModelRetired(modelID string) *Error {
	return &Error{
		Code: CodeConfiguredModelRetired,
		Message: fmt.Sprintf(
			"Configured model %q was retired; this agent version's model is no longer available.",
			modelID,
		),
	}
}
