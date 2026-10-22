package runworker_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runoutcome"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	runworker "github.com/Stackdome/Axernel-Strands/supervisor/internal/worker"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("completing runs from saved execution facts", func() {
	ctx := context.Background()
	var store *sqlite.Store
	var events *sqlite.RunEventStore
	var submissions *sqlite.RunSubmissionStore
	var service *completionServiceProbe
	var execution *executionProbe
	var w *runworker.RunWorker
	var run models.Run
	var captures int
	var captureErr error

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		events = sqlite.NewRunEventStore(store)
		submissions = sqlite.NewRunSubmissionStore(store)
		service = &completionServiceProbe{RunService: services.NewRunService(services.RunServiceSpec{
			Runs: store, Submissions: submissions,
		})}
		execution = &executionProbe{child: runnerprocess.State{Phase: runnerprocess.PhaseAbsent, RunAttempt: 2}}
		captures = 0
		captureErr = nil
		run = models.Run{
			ID:     "checkpoint-run",
			Spec:   models.RunSpec{CheckpointEnabled: true, Limits: models.RunLimits{DeadlineAt: time.Now().Add(-time.Minute)}},
			Status: models.RunStatus{RunAttempt: 2},
		}
		w = runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: service, Execution: execution,
			Outcomes: runoutcome.NewEvaluator(runoutcome.EvaluatorSpec{Events: events, Submissions: submissions}),
			Logger:   logger.NewLoggerWithWriter(GinkgoWriter),
			Checkpointer: checkpointerFunc(func(ctx context.Context, runID string) (models.RunCheckpoint, error) {
				captures++
				saved, err := store.Get(ctx, runID)
				Expect(err).NotTo(HaveOccurred())
				Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
				Expect(saved.Status.IsConditionTrue(models.RunExecutionCompletedCondition)).To(BeTrue())
				condition := models.FindStatusCondition(saved.Status.Conditions, models.RunCheckpointReadyCondition)
				Expect(condition.Reason).To(Equal(models.RunCheckpointCapturingReason))
				return models.RunCheckpoint{Path: "/axernel/state/checkpoints/" + runID + ".tar.gz", SizeBytes: 100}, captureErr
			}),
		})
	})
	JustBeforeEach(func() {
		_, _, err := store.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
	})
	saveSubmission := func(submission models.AcceptedSubmission) {
		_, err := submissions.Create(ctx, models.RunSubmission{RunID: run.ID, RunAttempt: 2, Submission: submission})
		Expect(err).NotTo(HaveOccurred())
	}
	saveResult := func() {
		saveSubmission(models.AcceptedSubmission{Result: &models.AcceptedResult{Value: json.RawMessage(`{"summary":"Done"}`)}})
	}
	savedRun := func() models.Run {
		saved, err := store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		return saved
	}
	reconcile := func() error {
		_, err := w.Execute(ctx, runworker.RunOperand{ID: run.ID})
		return err
	}
	saveFinished := func(status models.RunnerExecutionStatus) {
		Expect(events.AppendEvent(ctx, &models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID:      run.ID,
				RunAttempt: 2,
				Type:       models.RunnerEventExecutionFinished,
			},
			Status: status,
		})).To(Succeed())
	}

	DescribeTable(
		"captures accepted outcomes without a pending condition",
		func(phase runnerprocess.Phase, submission models.AcceptedSubmission) {
			execution.child.Phase = phase
			saveSubmission(submission)
			sessionID := "saved-session"
			Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{
					RunID:      run.ID,
					RunAttempt: 2,
					Type:       models.RunnerEventSessionReady,
				},
				SessionID: &sessionID,
			})).To(Succeed())
			Expect(reconcile()).To(Succeed())
			saved := savedRun()
			Expect(saved.Status.RunAttempt).To(Equal(2))
			Expect(saved.Status.SessionID).To(HaveValue(Equal(sessionID)))
			Expect(saved.Status.IsConditionTrue(models.RunExecutionCompletedCondition)).To(BeTrue())
			Expect(saved.Status.IsConditionTrue(models.RunCheckpointReadyCondition)).To(BeTrue())
			Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
			Expect(saved.Status.Checkpoint.Path).To(Equal("/axernel/state/checkpoints/checkpoint-run.tar.gz"))
			Expect(execution.started).To(BeEmpty())
			Expect(captures).To(Equal(1))
			Expect(reconcile()).To(Succeed())
			Expect(savedRun().Status).To(Equal(saved.Status))
			Expect(captures).To(Equal(1))
		},
		Entry(
			"result after supervisor restart",
			runnerprocess.PhaseAbsent,
			models.AcceptedSubmission{Result: &models.AcceptedResult{Value: json.RawMessage(`{}`)}},
		),
		Entry(
			"needs input after supervisor restart",
			runnerprocess.PhaseAbsent,
			models.AcceptedSubmission{
				NeedsInput: &models.NeedsInputSubmission{
					Questions: []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}},
				},
			},
		),
		Entry(
			"unable to complete after supervisor restart",
			runnerprocess.PhaseAbsent,
			models.AcceptedSubmission{
				UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Required resource is unavailable."},
			},
		),
		Entry(
			"result after observed process exit",
			runnerprocess.PhaseExited,
			models.AcceptedSubmission{Result: &models.AcceptedResult{Value: json.RawMessage(`{}`)}},
		),
	)

	DescribeTable(
		"recovers accepted runs regardless of previous checkpoint progress",
		func(status models.RunConditionStatus, reason string) {
			saveResult()
			if status == models.RunConditionTrue {
				Expect(service.RecordCheckpointReady(ctx, run.ID, 2, models.RunCheckpoint{
					Path: "/axernel/state/checkpoints/checkpoint-run.tar.gz", SizeBytes: 100,
				})).To(Succeed())
			} else {
				Expect(service.RecordCheckpointNotReady(ctx, run.ID, 2, reason, "Previous capture progress.")).To(Succeed())
			}
			Expect(reconcile()).To(Succeed())
			Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
			Expect(execution.started).To(BeEmpty())
			if status == models.RunConditionTrue {
				Expect(captures).To(BeZero())
			} else {
				Expect(captures).To(Equal(1))
			}
		},
		Entry("pending", models.RunConditionFalse, models.RunCheckpointPendingReason),
		Entry("capturing", models.RunConditionFalse, models.RunCheckpointCapturingReason),
		Entry("previous capture failed", models.RunConditionFalse, models.RunCheckpointCaptureFailedReason),
		Entry("ready", models.RunConditionTrue, models.RunCheckpointCapturedReason),
	)

	It("retries only capture when a previous capture failed", func() {
		saveResult()
		captureErr = errors.New("disk unavailable")
		Expect(reconcile()).To(MatchError(captureErr))
		Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		executionCompleted := *models.FindStatusCondition(savedRun().Status.Conditions, models.RunExecutionCompletedCondition)
		Expect(executionCompleted.ObservedRunAttempt).To(Equal(2))
		captureErr = nil
		Expect(reconcile()).To(Succeed())
		Expect(
			*models.FindStatusCondition(savedRun().Status.Conditions, models.RunExecutionCompletedCondition),
		).To(Equal(executionCompleted))
		Expect(captures).To(Equal(2))
		Expect(execution.started).To(BeEmpty())
		Expect(savedRun().Status.RunAttempt).To(Equal(2))
	})

	It("does not recapture after readiness was saved but completion failed", func() {
		saveResult()
		service.completeErr = errors.New("completion write unavailable")
		Expect(reconcile()).To(MatchError(service.completeErr))
		Expect(savedRun().Status.IsConditionTrue(models.RunCheckpointReadyCondition)).To(BeTrue())
		Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		service.completeErr = nil
		Expect(reconcile()).To(Succeed())
		Expect(captures).To(Equal(1))
		Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
	})

	It("does not use checkpoint readiness from a previous attempt", func() {
		saveResult()
		Expect(service.RecordCheckpointReady(ctx, run.ID, 1, models.RunCheckpoint{Path: "/old.tar.gz"})).To(Succeed())
		Expect(reconcile()).To(Succeed())
		Expect(captures).To(Equal(1))
		Expect(savedRun().Status.Checkpoint.Path).NotTo(Equal("/old.tar.gz"))
	})

	It("does not treat checkpoint progress as an accepted execution outcome", func() {
		Expect(service.RecordCheckpointNotReady(ctx, run.ID, 2, models.RunCheckpointCapturingReason, "Capturing.")).To(Succeed())
		Expect(reconcile()).To(Succeed())
		// With no accepted outcome, the expired run fails rather than capturing a checkpoint.
		Expect(savedRun().Status.Failure.Code).To(Equal(models.RunFailureDeadlineExceeded))
		Expect(captures).To(BeZero())
	})

	It("waits for an active runner to stop before capturing", func() {
		saveResult()
		execution.child.Phase = runnerprocess.PhaseRunning
		Expect(reconcile()).To(Succeed())
		Expect(captures).To(BeZero())
		Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		Expect(execution.stopped).To(Equal([]string{run.ID}))
		Expect(savedRun().Status.IsConditionTrue(models.RunExecutionCompletedCondition)).To(BeFalse())
	})

	DescribeTable(
		"completes nonaccepted outcomes without checkpointing",
		func(status models.RunnerExecutionStatus, condition models.RunConditionType) {
			saveFinished(status)
			Expect(reconcile()).To(Succeed())
			saved := savedRun()
			Expect(saved.Status.IsConditionTrue(condition)).To(BeTrue())
			Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
			Expect(captures).To(BeZero())
			Expect(execution.started).To(BeEmpty())
		},
		Entry("failed", models.RunnerExecutionFailed, models.RunFailedCondition),
		Entry("interrupted", models.RunnerExecutionCancelled, models.RunInterruptedCondition),
	)

	It("records protocol failure for a success event without a submission", func() {
		saveFinished(models.RunnerExecutionCompleted)
		Expect(reconcile()).To(Succeed())
		Expect(savedRun().Status.Failure.Code).To(Equal(models.RunFailureRunnerProtocol))
		Expect(savedRun().Status.IsConditionTrue(models.RunExecutionCompletedCondition)).To(BeFalse())
		Expect(captures).To(BeZero())
	})

	It("preserves an existing failure when its process is absent", func() {
		failure := models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: "Invalid startup event."}
		Expect(service.RecordFailure(ctx, run.ID, 2, failure)).To(Succeed())
		saveResult()
		Expect(reconcile()).To(Succeed())
		Expect(savedRun().Status.Failure).To(Equal(&failure))
		Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		Expect(captures).To(BeZero())
	})

	Context("when checkpointing is disabled", func() {
		BeforeEach(func() { run.Spec.CheckpointEnabled = false })
		It("completes an accepted outcome without capture", func() {
			saveResult()
			Expect(reconcile()).To(Succeed())
			Expect(savedRun().Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
			Expect(savedRun().Status.IsConditionTrue(models.RunExecutionCompletedCondition)).To(BeTrue())
			Expect(captures).To(BeZero())
		})
	})
})

type completionServiceProbe struct {
	services.RunService
	completeErr error
}

func (s *completionServiceProbe) RecordProcessingCompleted(ctx context.Context, runID string, runAttempt int) error {
	if s.completeErr != nil {
		return s.completeErr
	}
	return s.RunService.RecordProcessingCompleted(ctx, runID, runAttempt)
}
