package errors

import (
	"fmt"
	"time"
)

const (
	RunFailureDirectModelAPIFormatUnsupported = "direct_model_api_format_unsupported"
	RunFailureModelGatewayAccess              = "model_gateway_access_invalid"
	RunFailureMCPAccessInvalid                = "mcp_access_invalid"
	RunFailureComputeInstanceLost             = "compute_instance_lost"
	RunFailureComputeInstanceLimitExhausted   = "compute_instance_limit_exhausted"
	RunFailureComputeInstanceRecordMissing    = "compute_instance_record_missing"
	RunFailureSessionComputeReferenceMissing  = "session_compute_reference_missing"
	RunFailureSessionStateUnavailable         = "session_state_unavailable"
	RunFailureSupervisorProtocol              = "supervisor_protocol_failed"
	RunFailureSupervisorExecution             = "supervisor_execution_failed"
	RunFailureSupervisorInterrupted           = "supervisor_execution_interrupted"
	RunFailureProviderLifetimeExceeded        = "provider_lifetime_exceeded"
	RunFailureArtifactLimitExceeded           = "artifact_limit_exceeded"
	RunFailureArtifactUnavailable             = "artifact_unavailable"
)

const (
	CodeInputRequired          Code = "input_required"
	CodeInputRequestSuperseded Code = "input_request_superseded"
)

func InputRequired(runID string) *Error {
	return &Error{
		Code: CodeInputRequired,
		Message: fmt.Sprintf(
			"Run %q is waiting for a reply. Reply to it, or set replacePendingInput to start a new task.",
			runID,
		),
	}
}

func InputRequestSuperseded(runID string) *Error {
	return &Error{
		Code:    CodeInputRequestSuperseded,
		Message: fmt.Sprintf("Run %q is no longer waiting for a reply. Start a new task.", runID),
	}
}

func DirectModelAPIFormatUnsupported(format string) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureDirectModelAPIFormatUnsupported,
		Message: fmt.Sprintf(
			"Direct model access does not support API format %q; the runner requires OpenAI Chat Completions.",
			format,
		),
	}
}

func MCPAccessInvalid(message string) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureMCPAccessInvalid,
		Message: message,
	}
}

func ModelGatewayAccessInvalid(message string) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureModelGatewayAccess,
		Message: message,
	}
}

func ArtifactLimitExceeded(limit int32) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureArtifactLimitExceeded,
		Message: fmt.Sprintf(
			"The agent's artifact requirements exceed the platform limit of %d files per run.",
			limit,
		),
	}
}

func ArtifactUnavailable(name string, fileName string, cause error) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureArtifactUnavailable,
		Message: fmt.Sprintf("Artifact %q (%s) is missing from the sandbox, a symlink, or not a regular file.", name, fileName),
		Cause:   cause,
	}
}

type TerminalRunError struct {
	Code    string
	Message string
	Cause   error
}

func (e *TerminalRunError) Error() string {
	return e.Message
}

func (e *TerminalRunError) Unwrap() error {
	return e.Cause
}

func SupervisorProtocolFailure(message string) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureSupervisorProtocol,
		Message: message,
	}
}

func ProviderLifetimeExceeded(
	timeoutMinutes int32,
	preparationAllowance time.Duration,
	maxLifetimeMinutes int32,
) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureProviderLifetimeExceeded,
		Message: fmt.Sprintf(
			"Run timeout of %d minutes plus %s preparation allowance exceeds provider maximum lifetime of %d minutes.",
			timeoutMinutes, preparationAllowance, maxLifetimeMinutes,
		),
	}
}

func SessionStateUnavailable(sessionID string) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureSessionStateUnavailable,
		Message: fmt.Sprintf(
			"Session %q cannot continue because its compute instance is unavailable and no usable checkpoint is available.",
			sessionID,
		),
	}
}

func ComputeInstanceLost(runID string) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureComputeInstanceLost,
		Message: fmt.Sprintf(
			"Run %q lost its compute instance after it started, and the session has no checkpoint to restart from. "+
				"Start a new run to try again.",
			runID,
		),
	}
}

func ComputeInstanceLimitExhausted(runID string, limit int) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureComputeInstanceLimitExhausted,
		Message: fmt.Sprintf("Run %q exhausted its limit of %d compute instances.", runID, limit),
	}
}

func ComputeInstanceRecordMissing(instanceID string) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureComputeInstanceRecordMissing,
		Message: fmt.Sprintf(
			"Compute instance %q has no database record; its provider state cannot be verified.",
			instanceID,
		),
	}
}

func SessionComputeReferenceMissing(sessionID string) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureSessionComputeReferenceMissing,
		Message: fmt.Sprintf(
			"Session %q has no current compute reference while replacing its previous instance.",
			sessionID,
		),
	}
}

func SupervisorExecutionFailed(code string, message string) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureSupervisorExecution,
		Message: fmt.Sprintf("Supervisor execution failed (%s): %s", code, message),
	}
}

func SupervisorExecutionInterrupted() *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureSupervisorInterrupted,
		Message: "Supervisor execution was interrupted.",
	}
}
