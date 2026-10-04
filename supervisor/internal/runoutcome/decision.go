package runoutcome

import (
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
)

type Kind string

const (
	RetryRunner Kind = "retry_runner"
	Failed      Kind = "failed"
	Interrupted Kind = "interrupted"
	Accepted    Kind = "accepted"
)

// Decision describes what the saved execution facts establish; it does not change run status.
type Decision struct {
	Kind    Kind
	Failure *models.RunFailure
	Reason  string
}

func decide(event *models.RunnerExecutionFinishedEvent, process runnerprocess.ProcessObservation, hasSubmission bool) Decision {
	switch {
	case process.EventCaptureError != nil:
		return failed(models.RunFailureEventCapture, process.EventCaptureError.Error())
	case process.AuditCaptureError != nil:
		return failed(models.RunFailureAuditCapture, process.AuditCaptureError.Error())
	case event == nil:
		// The process may have exited after its submission was accepted.
		if hasSubmission {
			return Decision{Kind: Accepted}
		}
		return Decision{Kind: RetryRunner}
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
		return Decision{Kind: Interrupted, Reason: reason}

	case models.RunnerExecutionCompleted, models.RunnerExecutionNeedsInput, models.RunnerExecutionUnableToComplete:
		if !hasSubmission {
			return failed(models.RunFailureRunnerProtocol, "Runner reported success without an accepted submission.")
		}
		return Decision{Kind: Accepted}

	default:
		return failed(models.RunFailureRunnerProtocol, "Runner reported an unsupported execution status.")
	}
}

func failed(code models.RunFailureCode, message string) Decision {
	return Decision{Kind: Failed, Failure: &models.RunFailure{Code: code, Message: message}}
}
