package errors

const (
	CodeComputeProviderInUse       Code = "compute_provider_in_use"
	CodeComputeProviderUnavailable Code = "compute_provider_unavailable"
)

func ComputeProviderCredentialsRefused(cause error) *Error {
	return &Error{
		Code:    CodeInvalidRequest,
		Message: "The compute provider refused these credentials.",
		Cause:   cause,
	}
}

func ComputeProviderIdentityNotFound(cause error) *Error {
	return &Error{
		Code:    CodeInvalidRequest,
		Message: "The configured compute provider could not be found with these credentials.",
		Cause:   cause,
	}
}

func ComputeProviderIdentityMismatch() *Error {
	return InvalidRequest(
		"These credentials do not match this compute provider's account. Register a new compute provider instead.",
	)
}

func ComputeProviderInUse(cause error) *Error {
	return &Error{
		Code: CodeComputeProviderInUse,
		Message: "These credentials cannot reach the provider's running sandboxes. " +
			"Use credentials from the same workspace, or close the sessions using it first.",
		Cause: cause,
	}
}

func ComputeProviderUnavailable(cause error) *Error {
	return &Error{
		Code:    CodeComputeProviderUnavailable,
		Message: "The credentials could not be checked with the compute provider. Try again.",
		Cause:   cause,
	}
}
