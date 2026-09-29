package runfinalizer

import (
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
)

type decisionKind string

const (
	decisionFailed                   decisionKind = "failed"
	decisionInterrupted              decisionKind = "interrupted"
	decisionVerifyAcceptedSubmission decisionKind = "verify_accepted_submission"
)

// decision describes the next finalization action, not a persisted run status.
type decision struct {
	Kind            decisionKind
	ExecutionStatus models.RunnerExecutionStatus
	Failure         *models.RunFailure
	Reason          string
}

func decide(event *models.RunnerExecutionFinishedEvent, process runnerprocess.ProcessObservation) decision {
	switch {
	case process.EventCaptureError != nil:
		return failed(models.RunFailureEventCapture, process.EventCaptureError.Error())
	case process.AuditCaptureError != nil:
		return failed(models.RunFailureAuditCapture, process.AuditCaptureError.Error())
	case event == nil:
		return failed(models.RunFailureRunnerProtocol, "Runner exited without a saved execution.finished event.")
	}

	switch event.Status {
	case models.RunnerExecutionFailed:
		if event.Error == nil {
			return failed(models.RunFailureRunnerProtocol, "Runner reported failed without failure details.")
		}
		return failed(models.RunFailureCode(event.Error.Code), event.Error.Message)

	case models.RunnerExecutionCancelled:
		reason := "Runner reported cancellation."
		if event.Reason != nil {
			reason = *event.Reason
		}
		return decision{Kind: decisionInterrupted, Reason: reason}

	case models.RunnerExecutionCompleted, models.RunnerExecutionNeedsInput, models.RunnerExecutionUnableToComplete:
		if process.ExitError != nil {
			return failed(models.RunFailureRunnerProtocol, process.ExitError.Error())
		}
		return decision{Kind: decisionVerifyAcceptedSubmission, ExecutionStatus: event.Status}

	default:
		return failed(models.RunFailureRunnerProtocol, "Runner reported an unsupported execution status.")
	}
}

func failed(code models.RunFailureCode, message string) decision {
	return decision{Kind: decisionFailed, Failure: &models.RunFailure{Code: code, Message: message}}
}
