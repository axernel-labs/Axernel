package errors

import "fmt"

const (
	CodeArtifactNotReady          Code = "artifact_not_ready"
	CodeArtifactSourceUnavailable Code = "artifact_source_unavailable"
	CodeArtifactSourceMismatch    Code = "artifact_source_mismatch"
)

func ArtifactSourceUnavailable(instanceID string) *Error {
	return &Error{
		Code: CodeArtifactSourceUnavailable,
		Message: fmt.Sprintf(
			"Artifact source instance %q is unavailable.",
			instanceID,
		),
	}
}

func ArtifactSourceMismatch(instanceID string, runID string) *Error {
	return &Error{
		Code: CodeArtifactSourceMismatch,
		Message: fmt.Sprintf(
			"Artifact source instance %q does not belong to the session of run %q.",
			instanceID,
			runID,
		),
	}
}

func ArtifactNotReady(artifactID string) *Error {
	return &Error{
		Code:    CodeArtifactNotReady,
		Message: fmt.Sprintf("Artifact %q is not ready for download.", artifactID),
	}
}
