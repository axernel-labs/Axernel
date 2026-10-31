package errors

import "fmt"

const CodeComputeInstanceUnavailable Code = "compute_instance_unavailable"

func ComputeInstanceUnavailable(instanceID string) *Error {
	return &Error{
		Code: CodeComputeInstanceUnavailable,
		Message: fmt.Sprintf(
			"Compute instance %q is unavailable for a run claim.",
			instanceID,
		),
	}
}
