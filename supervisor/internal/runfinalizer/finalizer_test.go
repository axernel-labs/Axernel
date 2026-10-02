package runfinalizer

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/worker/workermanager"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("finalizing saved runner outcomes", func() {
	ctx := context.Background()
	var run models.Run
	var store *sqlite.Store
	var events *sqlite.RunEventStore
	var submissions *sqlite.RunSubmissionStore
	var subject *finalizer

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		run = models.Run{ID: "run-1", Status: models.RunStatus{RunAttempt: 2}, Spec: models.RunSpec{
			Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)},
			Input: models.RunInput{Data: json.RawMessage(`{}`)},
		}}
		_, _, err = store.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
		events = sqlite.NewRunEventStore(store)
		submissions = sqlite.NewRunSubmissionStore(store)
		queue := workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: 1, Logger: logger.NewLoggerWithWriter(GinkgoWriter),
		})
		service := services.NewRunService(services.RunServiceSpec{Runs: store, Submissions: sqlite.NewRunSubmissionStore(store), Queue: queue})
		subject = NewFinalizer(FinalizerSpec{Events: events, Submissions: submissions, Status: service, Logger: logger.NewLoggerWithWriter(GinkgoWriter)})
	})

	saveEvent := func(status models.RunnerExecutionStatus) {
		Expect(events.AppendEvent(ctx, &models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: run.ID, RunAttempt: 2,
				Sequence: 1, Timestamp: time.Now().UTC(), Type: models.RunnerEventExecutionFinished,
			}, Status: status,
		})).To(Succeed())
	}
	saveSubmission := func(attempt int) {
		_, err := submissions.Create(ctx, models.RunSubmission{RunID: run.ID, RunAttempt: attempt,
			Submission: models.AcceptedSubmission{Result: &models.AcceptedResult{Value: json.RawMessage(`{"summary":"Done"}`)}},
		})
		Expect(err).NotTo(HaveOccurred())
	}
	savedRun := func() models.Run {
		saved, err := store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		return saved
	}
	expectTerminal := func(phase string) {
		saved := savedRun()
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		for _, condition := range saved.Status.Conditions {
			Expect(condition.ObservedRunAttempt).To(Equal(2))
		}
		response, err := presenters.PresentRun(saved)
		Expect(err).NotTo(HaveOccurred())
		Expect(response.Status.Phase).To(Equal(phase))
		unfinished, err := store.ListUnfinishedRunIDs(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(unfinished).To(BeEmpty())
	}

	DescribeTable("completes accepted outcomes without comparing submission kinds",
		func(status models.RunnerExecutionStatus) {
			saveEvent(status)
			saveSubmission(2)
			Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{})).To(BeFalse())
			expectTerminal("completed")
			Expect(savedRun().Status.Failure).To(BeNil())
		},
		Entry("completed", models.RunnerExecutionCompleted),
		Entry("needs input", models.RunnerExecutionNeedsInput),
		Entry("unable to complete", models.RunnerExecutionUnableToComplete),
	)

	DescribeTable("completes an accepted submission despite a process exit error",
		func(withFinalEvent bool) {
			saveSubmission(2)
			if withFinalEvent {
				saveEvent(models.RunnerExecutionCompleted)
			}
			retry, err := subject.Finalize(ctx, run, runnerprocess.ProcessObservation{ExitError: errors.New("signal: killed")})
			Expect(err).NotTo(HaveOccurred())
			Expect(retry).To(BeFalse())
			expectTerminal("completed")
		},
		Entry("with a final event", true),
		Entry("without a final event", false),
	)

	It("requests retry without marking the attempt completed when both outcome records are missing", func() {
		saveSubmission(1)
		before := savedRun().Status
		retry, err := subject.Finalize(ctx, run, runnerprocess.ProcessObservation{ExitError: errors.New("signal: killed")})
		Expect(err).NotTo(HaveOccurred())
		Expect(retry).To(BeTrue())
		Expect(savedRun().Status).To(Equal(before))
		unfinished, err := store.ListUnfinishedRunIDs(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(unfinished).To(ContainElement(run.ID))
	})

	It("keeps capture failure terminal even with an accepted submission", func() {
		saveSubmission(2)
		retry, err := subject.Finalize(ctx, run, runnerprocess.ProcessObservation{EventCaptureError: errors.New("database write failed")})
		Expect(err).NotTo(HaveOccurred())
		Expect(retry).To(BeFalse())
		expectTerminal("failed")
		Expect(savedRun().Status.Failure.Code).To(Equal(models.RunFailureEventCapture))
	})

	It("fails when this attempt has no accepted submission", func() {
		saveEvent(models.RunnerExecutionCompleted)
		saveSubmission(1)
		Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{})).To(BeFalse())
		expectTerminal("failed")
		Expect(savedRun().Status.Failure).To(Equal(&models.RunFailure{
			Code: models.RunFailureRunnerProtocol, Message: "Runner reported success without an accepted submission.",
		}))
	})

	It("preserves a failure already recorded by the reconciler", func() {
		failure := models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: "Invalid session event"}
		Expect(store.RecordFailure(ctx, run.ID, 2, failure)).To(Succeed())
		run = savedRun()
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{EventCaptureError: errors.New("capture stopped")})).To(BeFalse())
		expectTerminal("failed")
		Expect(savedRun().Status.Failure).To(Equal(&failure))
		Expect(models.FindStatusCondition(savedRun().Status.Conditions, models.RunFailedCondition)).To(Equal(
			models.FindStatusCondition(run.Status.Conditions, models.RunFailedCondition),
		))
	})

	It("records stream capture failure", func() {
		Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{AuditCaptureError: errors.New("audit unavailable")})).To(BeFalse())
		expectTerminal("failed")
		Expect(savedRun().Status.Failure.Code).To(Equal(models.RunFailureAuditCapture))
	})

	It("records interruption as finished supervisor processing", func() {
		saveEvent(models.RunnerExecutionCancelled)
		Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{})).To(BeFalse())
		expectTerminal("interrupted")
		status := savedRun().Status
		Expect(status.IsConditionTrue(models.RunInterruptedCondition)).To(BeTrue())
		Expect(models.FindStatusCondition(status.Conditions, models.RunInterruptedCondition).Message).To(Equal("Runner reported cancellation."))
	})

	DescribeTable("repeated finalization leaves status unchanged",
		func(status models.RunnerExecutionStatus) {
			saveEvent(status)
			saveSubmission(2)
			Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{})).To(BeFalse())
			first := savedRun()
			Expect(subject.Finalize(ctx, first, runnerprocess.ProcessObservation{})).To(BeFalse())
			Expect(savedRun().Status).To(Equal(first.Status))
		},
		Entry("completed", models.RunnerExecutionCompleted),
		Entry("interrupted", models.RunnerExecutionCancelled),
		Entry("failed", models.RunnerExecutionFailed),
	)

	It("merges terminal conditions without replacing other status fields", func() {
		saveEvent(models.RunnerExecutionCompleted)
		saveSubmission(2)
		Expect(store.RecordSessionID(ctx, run.ID, "session-1")).To(Succeed())
		Expect(store.RecordExecutionStarted(ctx, run.ID, time.Now().UTC())).To(Succeed())
		Expect(store.IncrementSubmissionAttempts(ctx, run.ID)).To(Succeed())
		before := savedRun().Status
		Expect(subject.Finalize(ctx, run, runnerprocess.ProcessObservation{})).To(BeFalse())
		after := savedRun().Status
		Expect(after.SessionID).To(Equal(before.SessionID))
		Expect(after.StartedAt).To(Equal(before.StartedAt))
		Expect(after.SubmissionAttempts).To(Equal(before.SubmissionAttempts))
		Expect(after.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
		Expect(after.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
	})

	It("returns storage errors for the worker to retry", func() {
		Expect(store.Close()).To(Succeed())
		retry, err := subject.Finalize(ctx, run, runnerprocess.ProcessObservation{})
		Expect(retry).To(BeFalse())
		Expect(err).To(MatchError(ContainSubstring("read final event for run run-1")))
	})
})
