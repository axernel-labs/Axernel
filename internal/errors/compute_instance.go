package errors

import "fmt"

const (
	CodeComputeInstanceClaimMismatch   Code = "compute_instance_claim_mismatch"
	CodeComputeInstanceUnavailable     Code = "compute_instance_unavailable"
	CodeSessionComputeInstanceMismatch Code = "session_compute_instance_mismatch"
)

func ComputeInstanceUnavailable(instanceID string) *Error {
	return &Error{
		Code: CodeComputeInstanceUnavailable,
		Message: fmt.Sprintf(
			"Compute instance %q is unavailable for a run claim.",
			instanceID,
		),
	}
}

func SessionComputeInstanceMismatch(sessionID string) *Error {
	return &Error{
		Code: CodeSessionComputeInstanceMismatch,
		Message: fmt.Sprintf(
			"Session %q no longer references the expected compute instance.",
			sessionID,
		),
	}
}

func ComputeInstanceClaimMismatch(instanceID, runID string) *Error {
	return &Error{
		Code: CodeComputeInstanceClaimMismatch,
		Message: fmt.Sprintf(
			"Compute instance %q is claimed by a different run than %q.",
			instanceID,
			runID,
		),
	}
}
