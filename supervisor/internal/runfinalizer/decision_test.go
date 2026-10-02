package runfinalizer

import (
	"errors"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRunFinalizer(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Finalizer")
}

var _ = Describe("deciding how to finalize a run", func() {
	DescribeTable("requires submission verification after a clean exit",
		func(status models.RunnerExecutionStatus) {
			result := decide(&models.RunnerExecutionFinishedEvent{Status: status}, runnerprocess.ProcessObservation{})
			Expect(result).To(Equal(decision{Kind: decisionVerifyAcceptedSubmission}))
		},
		Entry("result", models.RunnerExecutionCompleted),
		Entry("needs input", models.RunnerExecutionNeedsInput),
		Entry("unable to complete", models.RunnerExecutionUnableToComplete),
	)

	DescribeTable("verifies submission despite an unsuccessful process exit",
		func(status models.RunnerExecutionStatus) {
			result := decide(&models.RunnerExecutionFinishedEvent{Status: status}, runnerprocess.ProcessObservation{
				ExitError: errors.New("exit status 1"),
			})
			Expect(result).To(Equal(decision{Kind: decisionVerifyAcceptedSubmission}))
		},
		Entry("result", models.RunnerExecutionCompleted),
		Entry("needs input", models.RunnerExecutionNeedsInput),
		Entry("unable to complete", models.RunnerExecutionUnableToComplete),
	)

	DescribeTable("gives capture failures precedence over the reported outcome and exit error",
		func(process runnerprocess.ProcessObservation, code models.RunFailureCode, message string) {
			event := &models.RunnerExecutionFinishedEvent{
				Status: models.RunnerExecutionFailed,
				Error:  &models.RunnerFailure{Code: "MODEL_FAILED", Message: "Model failed"},
			}
			Expect(decide(event, process)).To(Equal(decision{Kind: decisionFailed, Failure: &models.RunFailure{
				Code: code, Message: message,
			}}))
		},
		Entry("event capture takes precedence when both streams fail", runnerprocess.ProcessObservation{
			EventCaptureError: errors.New("event save failed"),
			AuditCaptureError: errors.New("audit save failed"),
			ExitError:         errors.New("exit status 1"),
		}, models.RunFailureEventCapture, "event save failed"),
		Entry("audit capture", runnerprocess.ProcessObservation{
			AuditCaptureError: errors.New("audit save failed"),
			ExitError:         errors.New("exit status 1"),
		}, models.RunFailureAuditCapture, "audit save failed"),
	)

	DescribeTable("preserves a reported failure regardless of the exit code",
		func(exitErr error) {
			event := &models.RunnerExecutionFinishedEvent{
				Status: models.RunnerExecutionFailed,
				Error:  &models.RunnerFailure{Code: "STEP_LIMIT_REACHED", Message: "Step limit reached"},
			}
			result := decide(event, runnerprocess.ProcessObservation{ExitError: exitErr})
			Expect(result).To(Equal(decision{Kind: decisionFailed, Failure: &models.RunFailure{
				Code: models.RunFailureCode("STEP_LIMIT_REACHED"), Message: "Step limit reached",
			}}))
		},
		Entry("clean exit", nil),
		Entry("unsuccessful exit", errors.New("exit status 1")),
	)

	It("preserves the cancellation reason even with an unsuccessful exit", func() {
		reason := "Cancellation requested"
		result := decide(&models.RunnerExecutionFinishedEvent{
			Status: models.RunnerExecutionCancelled, Reason: &reason,
		}, runnerprocess.ProcessObservation{ExitError: errors.New("signal: killed")})
		Expect(result).To(Equal(decision{Kind: decisionInterrupted, Reason: reason}))
	})

	It("supplies a reason when cancellation has none", func() {
		result := decide(&models.RunnerExecutionFinishedEvent{Status: models.RunnerExecutionCancelled}, runnerprocess.ProcessObservation{})
		Expect(result).To(Equal(decision{Kind: decisionInterrupted, Reason: "Runner reported cancellation."}))
	})

	It("checks for an accepted submission when no final event exists", func() {
		Expect(decide(nil, runnerprocess.ProcessObservation{ExitError: errors.New("killed")})).To(Equal(decision{Kind: decisionVerifyAcceptedSubmission}))
	})

	DescribeTable("reports missing or unsupported terminal information as a protocol failure",
		func(event *models.RunnerExecutionFinishedEvent, message string) {
			Expect(decide(event, runnerprocess.ProcessObservation{})).To(Equal(decision{
				Kind: decisionFailed, Failure: &models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: message},
			}))
		},
		Entry("failure without details", &models.RunnerExecutionFinishedEvent{Status: models.RunnerExecutionFailed}, "Runner reported failed without failure details."),
		Entry("unsupported outcome", &models.RunnerExecutionFinishedEvent{Status: models.RunnerExecutionStatus("unsupported")}, "Runner reported an unsupported execution status."),
	)
})
