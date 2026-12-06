package runoutcome

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("evaluating saved execution facts", func() {
	ctx := context.Background()
	var run models.Run
	var store *sqlite.Store
	var events *sqlite.RunEventStore
	var submissions *sqlite.RunSubmissionStore
	var subject *evaluator

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		run = models.Run{ID: "run-1", Status: models.RunStatus{RunAttempt: 2}}
		_, _, err = store.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
		events = sqlite.NewRunEventStore(store)
		submissions = sqlite.NewRunSubmissionStore(store)
		subject = NewEvaluator(EvaluatorSpec{Events: events, Submissions: submissions})
	})

	saveEvent := func(attempt int, status models.RunnerExecutionStatus) {
		Expect(events.AppendEvent(ctx, &models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID:      run.ID,
				RunAttempt: attempt,
				Sequence:   1,
				Timestamp:  time.Now().UTC(),
				Type:       models.RunnerEventExecutionFinished,
			}, Status: status,
		})).To(Succeed())
	}
	saveSubmission := func(attempt int) {
		_, err := submissions.Create(ctx, models.RunSubmission{RunID: run.ID, RunAttempt: attempt,
			Submission: models.AcceptedSubmission{Result: &models.AcceptedResult{Value: json.RawMessage(`{"summary":"Done"}`)}},
		})
		Expect(err).NotTo(HaveOccurred())
	}

	DescribeTable("accepts saved submissions for every successful runner outcome", func(status models.RunnerExecutionStatus) {
		saveEvent(2, status)
		saveSubmission(2)
		for range 2 {
			Expect(subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{})).To(Equal(Decision{Kind: Accepted}))
		}
		saved, err := store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Status).To(Equal(run.Status))
	},
		Entry("result", models.RunnerExecutionCompleted),
		Entry("needs input", models.RunnerExecutionNeedsInput),
		Entry("unable to complete", models.RunnerExecutionUnableToComplete),
	)

	It("accepts a submission saved before the runner died without a final event", func() {
		saveSubmission(2)
		Expect(
			subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{ExitError: errors.New("killed")}),
		).To(Equal(Decision{Kind: Accepted}))
	})
	It("retries when neither a final event nor a submission was saved", func() {
		Expect(subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{})).To(Equal(Decision{Kind: RetryRunner}))
	})
	It("rejects success without an accepted submission", func() {
		saveEvent(2, models.RunnerExecutionCompleted)
		result, err := subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Kind).To(Equal(Failed))
		Expect(result.Failure.Code).To(Equal(models.RunFailureRunnerProtocol))
	})
	It("ignores events and submissions from an earlier attempt", func() {
		saveEvent(1, models.RunnerExecutionCompleted)
		saveSubmission(1)
		Expect(subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{})).To(Equal(Decision{Kind: RetryRunner}))
	})
	It("does not substitute an earlier submission for the current attempt", func() {
		saveEvent(2, models.RunnerExecutionCompleted)
		saveSubmission(1)
		result, err := subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Kind).To(Equal(Failed))
	})
	It("gives capture errors precedence over an accepted submission", func() {
		saveSubmission(2)
		result, err := subject.Evaluate(
			ctx,
			run,
			runnerprocess.ProcessObservation{AuditCaptureError: errors.New("audit unavailable")},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Failure.Code).To(Equal(models.RunFailureAuditCapture))
	})
	It("returns storage errors without deciding an outcome", func() {
		Expect(store.Close()).To(Succeed())
		result, err := subject.Evaluate(ctx, run, runnerprocess.ProcessObservation{})
		Expect(err).To(MatchError(ContainSubstring("read final event for run run-1")))
		Expect(result).To(BeZero())
	})
})
