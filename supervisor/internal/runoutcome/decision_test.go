package runoutcome

import (
	"errors"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRunOutcome(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Outcome")
}

var _ = Describe("evaluating runner outcomes", func() {
	DescribeTable("recognizes an accepted outcome after a clean exit",
		func(status models.RunnerExecutionStatus) {
			result := decide(&models.RunnerExecutionFinishedEvent{Status: status}, runnerprocess.ProcessObservation{}, true)
			Expect(result).To(Equal(Decision{Kind: Accepted}))
		},
		Entry("result", models.RunnerExecutionCompleted),
		Entry("needs input", models.RunnerExecutionNeedsInput),
		Entry("unable to complete", models.RunnerExecutionUnableToComplete),
	)

	DescribeTable("recognizes an accepted outcome despite an unsuccessful process exit",
		func(status models.RunnerExecutionStatus) {
			result := decide(&models.RunnerExecutionFinishedEvent{Status: status}, runnerprocess.ProcessObservation{
				ExitError: errors.New("exit status 1"),
			}, true)
			Expect(result).To(Equal(Decision{Kind: Accepted}))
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
			Expect(decide(event, process, true)).To(Equal(Decision{Kind: Failed, Failure: &models.RunFailure{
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
			result := decide(event, runnerprocess.ProcessObservation{ExitError: exitErr}, true)
			Expect(result).To(Equal(Decision{Kind: Failed, Failure: &models.RunFailure{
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
		}, runnerprocess.ProcessObservation{ExitError: errors.New("signal: killed")}, true)
		Expect(result).To(Equal(Decision{Kind: Interrupted, Reason: reason}))
	})

	It("supplies a reason when cancellation has none", func() {
		result := decide(
			&models.RunnerExecutionFinishedEvent{Status: models.RunnerExecutionCancelled},
			runnerprocess.ProcessObservation{},
			true,
		)
		Expect(result).To(Equal(Decision{Kind: Interrupted, Reason: "Runner reported cancellation."}))
	})

	It("checks for an accepted submission when no final event exists", func() {
		Expect(
			decide(nil, runnerprocess.ProcessObservation{ExitError: errors.New("killed")}, true),
		).To(Equal(Decision{Kind: Accepted}))
	})

	DescribeTable(
		"reports missing or unsupported terminal information as a protocol failure",
		func(event *models.RunnerExecutionFinishedEvent, message string) {
			Expect(decide(event, runnerprocess.ProcessObservation{}, true)).To(Equal(Decision{
				Kind: Failed, Failure: &models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: message},
			}))
		},
		Entry(
			"failure without details",
			&models.RunnerExecutionFinishedEvent{Status: models.RunnerExecutionFailed},
			"Runner reported failed without failure details.",
		),
		Entry(
			"unsupported outcome",
			&models.RunnerExecutionFinishedEvent{Status: models.RunnerExecutionStatus("unsupported")},
			"Runner reported an unsupported execution status.",
		),
	)
})
