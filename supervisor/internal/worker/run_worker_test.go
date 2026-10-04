package runworker_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/worker/workermanager"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/attachments"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
	runworker "github.com/Stackdome/Axernel-Strands/supervisor/internal/worker"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRunWorker(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Worker")
}

var _ = Describe("reconciling saved startup events", func() {
	It("restores session and running status from persisted events", func() {
		ctx := context.Background()
		store, err := sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{}, Spec: models.RunSpec{Limits: models.RunLimits{DeadlineAt: time.Now().Add(time.Hour)}},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())

		events := sqlite.NewRunEventStore(store)
		startedAt := time.Date(2026, 9, 28, 8, 0, 0, 0, time.UTC)
		sessionID := "session-1"
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1,
				Timestamp: startedAt, Type: models.RunnerEventSessionReady,
			},
			SessionID: &sessionID,
		})).To(Succeed())
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 2,
				Timestamp: startedAt, Type: models.RunnerEventExecutionStarted,
			},
		})).To(Succeed())

		manager := workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: 1, Logger: logger.NewLoggerWithWriter(io.Discard),
		})
		service := services.NewRunService(services.RunServiceSpec{Runs: store, Submissions: sqlite.NewRunSubmissionStore(store), Queue: manager})
		w := runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: service,
			Execution: &executionProbe{child: runnerprocess.State{Phase: runnerprocess.PhaseRunning}},
			Finalizer: &finalizerProbe{},
			Logger:    logger.NewLoggerWithWriter(io.Discard),
		})
		Expect(manager.RegisterWorker(w, runworker.RunOperand{})).To(Succeed())
		Expect(manager.Start()).To(Succeed())
		DeferCleanup(manager.Stop)

		Eventually(func(g Gomega) {
			run, err := store.Get(ctx, "run-1")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
			g.Expect(run.Status.SessionID).NotTo(BeNil())
			g.Expect(*run.Status.SessionID).To(Equal(sessionID))
			g.Expect(run.Status.StartedAt).NotTo(BeNil())
			g.Expect(*run.Status.StartedAt).To(BeTemporally("==", startedAt))
		}, 5*time.Second).Should(Succeed())

		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
		Expect(*run.Status.SessionID).To(Equal(sessionID))
		Expect(*run.Status.StartedAt).To(BeTemporally("==", startedAt))
	})
})

var _ = Describe("reconciling child state", func() {
	var (
		ctx        context.Context
		store      *sqlite.Store
		events     *sqlite.RunEventStore
		execution  *executionProbe
		finalizer  *finalizerProbe
		service    services.RunService
		manager    *workermanager.WorkerManager
		workerLog  *bytes.Buffer
		deadline   time.Time
		w          *runworker.RunWorker
		captured   []string
		captureErr error
	)

	BeforeEach(func() {
		ctx = context.Background()
		deadline = time.Now().Add(time.Hour)
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Spec: models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}, Limits: models.RunLimits{DeadlineAt: deadline}},
			Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		events = sqlite.NewRunEventStore(store)
		execution = &executionProbe{}
		finalizer = &finalizerProbe{}
		manager = workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: 1, Logger: logger.NewLoggerWithWriter(io.Discard),
		})
		DeferCleanup(manager.Stop)
		service = services.NewRunService(services.RunServiceSpec{Runs: store, Submissions: sqlite.NewRunSubmissionStore(store), Queue: manager})
		workerLog = &bytes.Buffer{}
		captured = nil
		captureErr = nil
		w = runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: service,
			Execution: execution, Finalizer: finalizer,
			Logger: logger.NewLoggerWithWriter(workerLog),
			Checkpointer: checkpointerFunc(func(ctx context.Context, runID string) (models.RunCheckpoint, error) {
				captured = append(captured, runID)
				run, err := store.Get(ctx, runID)
				Expect(err).NotTo(HaveOccurred())
				condition := models.FindStatusCondition(run.Status.Conditions, models.RunCheckpointReadyCondition)
				Expect(condition).NotTo(BeNil())
				Expect(condition.Reason).To(Equal(models.RunCheckpointCapturingReason))
				return models.RunCheckpoint{Path: "/axernel/state/checkpoints/" + runID + ".tar.gz", SizeBytes: 100}, captureErr
			}),
		})
		Expect(manager.RegisterWorker(w, runworker.RunOperand{})).To(Succeed())
	})

	assign := func(credentials map[string]string) {
		_, _, err := service.Assign(ctx, "run-1", models.RunAssignment{
			Spec:        models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}, Limits: models.RunLimits{DeadlineAt: deadline}},
			Credentials: credentials,
		})
		Expect(err).NotTo(HaveOccurred())
	}

	deadlineRun := func(deadlineAt time.Time, withCredentials bool) {
		spec := models.RunSpec{
			Model:  models.ModelSpec{CredentialRef: "model-key"},
			Limits: models.RunLimits{DeadlineAt: deadlineAt},
		}
		_, _, err := store.Create(ctx, models.Run{ID: "deadline-run", Spec: spec})
		Expect(err).NotTo(HaveOccurred())
		if withCredentials {
			_, _, err = service.Assign(ctx, "deadline-run", models.RunAssignment{
				Spec: spec, Credentials: map[string]string{"model-key": "secret"},
			})
			Expect(err).NotTo(HaveOccurred())
		}
	}

	DescribeTable("enforces an expired deadline before launching or recovering",
		func(phase runnerprocess.Phase, withCredentials bool) {
			deadlineRun(time.Now().Add(-time.Minute), withCredentials)
			execution.child.Phase = phase
			finalizer.retry = true

			result, err := w.Execute(ctx, runworker.RunOperand{ID: "deadline-run"})

			Expect(err).NotTo(HaveOccurred())
			Expect(result.Requeue).To(BeFalse())
			Expect(result.RequeueAfter).To(BeZero())
			Expect(execution.started).To(BeEmpty())
			run, err := store.Get(ctx, "deadline-run")
			Expect(err).NotTo(HaveOccurred())
			Expect(run.Status.RunAttempt).To(BeZero())
			Expect(run.Status.Failure.Code).To(Equal(models.RunFailureDeadlineExceeded))
			Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		},
		Entry("before the first launch", runnerprocess.PhaseAbsent, true),
		Entry("while waiting for credentials", runnerprocess.PhaseAbsent, false),
		Entry("before recovering an exited runner", runnerprocess.PhaseExited, true),
	)

	It("records deadline failure before stopping and completes processing only after exit", func() {
		deadlineRun(time.Now().Add(-time.Minute), true)
		execution.child.Phase = runnerprocess.PhaseRunning
		execution.stopErr = errors.New("stop unavailable")

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "deadline-run"})

		Expect(err).To(MatchError(execution.stopErr))
		run, err := store.Get(ctx, "deadline-run")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Failure.Code).To(Equal(models.RunFailureDeadlineExceeded))
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		failure := run.Status.Failure
		execution.stopErr = nil
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "deadline-run"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.stopped).To(Equal([]string{"deadline-run", "deadline-run"}))
		Expect(finalizer.finalized).To(BeEmpty())
		finalizer.onFinalize = func(run models.Run) {
			Expect(run.Status.Failure).To(Equal(failure))
			Expect(service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)).To(Succeed())
		}
		execution.child.Phase = runnerprocess.PhaseExited
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "deadline-run"})
		Expect(err).NotTo(HaveOccurred())
		run, err = store.Get(ctx, "deadline-run")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		Expect(execution.started).To(BeEmpty())
	})

	DescribeTable("schedules a deadline check",
		func(phase runnerprocess.Phase, withCredentials, startupReady bool) {
			deadlineAt := time.Now().Add(10 * time.Second)
			deadlineRun(deadlineAt, withCredentials)
			execution.child.Phase = phase
			if startupReady {
				sessionID := "session-deadline"
				for _, kind := range []models.RunnerEventType{models.RunnerEventSessionReady, models.RunnerEventExecutionStarted} {
					Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
						RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "deadline-run", Type: kind, Timestamp: time.Now()},
						SessionID:           &sessionID,
					})).To(Succeed())
				}
			}
			before := time.Now()

			result, err := w.Execute(ctx, runworker.RunOperand{ID: "deadline-run"})

			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequeueAfter).To(BeNumerically(">", 0))
			Expect(result.RequeueAfter).To(BeNumerically("<=", deadlineAt.Sub(before)))
			Expect(result.RequeueAfter).To(BeNumerically(">=", time.Until(deadlineAt)))
		},
		Entry("after launch", runnerprocess.PhaseAbsent, true, false),
		Entry("while waiting for credentials", runnerprocess.PhaseAbsent, false, false),
		Entry("while waiting for startup events", runnerprocess.PhaseRunning, true, false),
		Entry("after startup events are recorded", runnerprocess.PhaseRunning, true, true),
	)

	It("finalizes an already-exited outcome even when reconciliation occurs after the deadline", func() {
		deadlineRun(time.Now().Add(-time.Minute), true)
		execution.child.Phase = runnerprocess.PhaseExited
		finalizer.onFinalize = func(run models.Run) {
			Expect(service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)).To(Succeed())
		}
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "deadline-run"})
		Expect(err).NotTo(HaveOccurred())
		Expect(finalizer.finalized).To(HaveLen(1))
		run, err := store.Get(ctx, "deadline-run")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		Expect(run.Status.Failure).To(BeNil())
	})

	It("waits for credentials when the child is absent", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(BeEmpty())
		Expect(workerLog.String()).To(ContainSubstring("run is waiting for a repeated assignment with credentials"))
		Expect(workerLog.String()).To(ContainSubstring("run-1"))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions).To(HaveLen(1))
		Expect(run.Status.Conditions[0].Type).To(Equal(models.RunAwaitingCredentialsCondition))
		Expect(run.Status.Conditions[0].Status).To(Equal(models.RunConditionTrue))
		Expect(run.Status.RunAttempt).To(Equal(0))

		assign(map[string]string{"model-key": "secret"})
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions[0].Status).To(Equal(models.RunConditionFalse))
	})

	It("preserves the execution-started observation while waiting for credentials", func() {
		startedAt := time.Date(2026, 9, 28, 8, 0, 0, 0, time.UTC)
		Expect(service.RecordSessionID(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", startedAt)).To(Succeed())
		execution.child.Phase = runnerprocess.PhaseAbsent

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
		Expect(run.Status.IsConditionTrue(models.RunAwaitingCredentialsCondition)).To(BeTrue())
	})

	It("starts an absent child with credentials from the assignment", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		credentials := map[string]string{"model-key": "secret"}
		assign(credentials)
		credentials["model-key"] = "changed-by-caller"
		stored, found := service.Credentials("run-1")
		Expect(found).To(BeTrue())
		Expect(stored).To(Equal(map[string]string{"model-key": "secret"}))
		stored["model-key"] = "changed-by-reader"

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(HaveLen(1))
		Expect(execution.started[0].ID).To(Equal("run-1"))
		Expect(execution.started[0].Status.RunAttempt).To(Equal(1))
		condition := models.FindStatusCondition(execution.started[0].Status.Conditions, models.RunAwaitingCredentialsCondition)
		Expect(condition).NotTo(BeNil())
		Expect(condition.Status).To(Equal(models.RunConditionFalse))
		Expect(condition.ObservedRunAttempt).To(Equal(1))
		Expect(execution.credentials).To(Equal([]map[string]string{{"model-key": "secret"}}))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(1))
		Expect(w.WorkQueue().Len()).To(Equal(1))
		Expect(finalizer.finalized).To(BeEmpty())
	})

	DescribeTable("selects the session before allocating an attempt",
		func(existingSession bool, reply bool, reportedSession bool, acknowledged bool) {
			spec := models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}, Limits: models.RunLimits{DeadlineAt: deadline}}
			sessionID := "session-1"
			if existingSession {
				spec.SessionID = &sessionID
			}
			if reply {
				spec.Input.Reply = &models.Reply{ToRunID: "previous-run"}
			}
			_, _, err := service.Assign(ctx, "session-run", models.RunAssignment{
				Spec: spec, Credentials: map[string]string{"model-key": "secret"},
			})
			Expect(err).NotTo(HaveOccurred())
			if reportedSession {
				Expect(service.RecordSessionID(ctx, "session-run", sessionID)).To(Succeed())
			}
			if acknowledged {
				Expect(service.RecordExecutionStarted(ctx, "session-run", time.Now())).To(Succeed())
			}
			execution.child.Phase = runnerprocess.PhaseAbsent

			_, err = w.Execute(ctx, runworker.RunOperand{ID: "session-run"})

			Expect(err).NotTo(HaveOccurred())
			Expect(execution.started).To(HaveLen(1))
			Expect(execution.started[0].Status.RunAttempt).To(Equal(1))
			selected := execution.sessions[0]
			Expect(selected.ResumeInterrupted).To(Equal(acknowledged))
			if existingSession || acknowledged {
				Expect(selected.ID).To(HaveValue(Equal(sessionID)))
			} else {
				Expect(selected.ID).To(BeNil())
			}
		},
		Entry("fresh task", false, false, false, false),
		Entry("new task in an existing conversation", true, false, false, false),
		Entry("reply in an existing conversation", true, true, false, false),
		Entry("generated session without acknowledged input", false, false, true, false),
		Entry("existing session without acknowledged input", true, false, true, false),
		Entry("acknowledged execution", false, false, true, true),
	)

	It("keeps resuming saved work after a recovery launch fails", func() {
		assign(map[string]string{"model-key": "secret"})
		Expect(service.RecordSessionID(ctx, "run-1", "saved-session")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", time.Now())).To(Succeed())
		execution.child.Phase = runnerprocess.PhaseAbsent
		execution.startErr = errors.New("launch failed")

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).To(MatchError(execution.startErr))
		execution.startErr = nil
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())

		Expect(execution.sessions).To(HaveLen(2))
		for _, session := range execution.sessions {
			Expect(session.ID).To(HaveValue(Equal("saved-session")))
			Expect(session.ResumeInterrupted).To(BeTrue())
		}
		Expect(execution.started[0].Status.RunAttempt).To(Equal(1))
		Expect(execution.started[1].Status.RunAttempt).To(Equal(2))
	})

	It("records protocol failure when acknowledged execution has no session ID", func() {
		assign(map[string]string{"model-key": "secret"})
		Expect(service.RecordExecutionStarted(ctx, "run-1", time.Now())).To(Succeed())
		execution.child.Phase = runnerprocess.PhaseAbsent

		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeTrue())
		Expect(execution.started).To(BeEmpty())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(0))
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
		Expect(run.Status.Failure.Code).To(Equal(models.RunFailureRunnerProtocol))
	})

	It("uses refreshed credentials from an identical assignment", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		assign(map[string]string{"model-key": "old-secret"})
		assign(map[string]string{"model-key": "new-secret"})

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.credentials).To(Equal([]map[string]string{{"model-key": "new-secret"}}))
	})

	DescribeTable("records terminal startup failures without retrying", func(cause error, code models.RunFailureCode) {
		execution.child.Phase = runnerprocess.PhaseAbsent
		execution.startErr = fmt.Errorf("prepare run: %w", cause)
		assign(map[string]string{"model-key": "secret"})

		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeFalse())
		Expect(result.RequeueAfter).To(BeZero())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
		Expect(run.Status.RunAttempt).To(Equal(1))
		Expect(run.Status.Failure).To(Equal(&models.RunFailure{Code: code, Message: execution.startErr.Error()}))
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())

		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(HaveLen(1))
	}, Entry("invalid attachment", attachments.ErrInvalidAttachment, models.RunFailureAttachmentValidation),
		Entry("invalid skill source", skills.ErrInvalidSkillSource, models.RunFailureSkillResolution),
		Entry("missing installed skills on resume", skills.ErrInstalledSkillsMissing, models.RunFailureSkillResolution))

	DescribeTable("keeps unclassified preparation errors retryable", func(cause error) {
		execution.child.Phase = runnerprocess.PhaseAbsent
		execution.startErr = cause
		assign(map[string]string{"model-key": "secret"})
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).To(MatchError(execution.startErr))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Failure).To(BeNil())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
	}, Entry("attachment I/O", errors.New("validate attachments: temporary filesystem error")),
		Entry("skill download", errors.New("resolve skills: GitHub temporarily unavailable")))

	It("propagates a failure to persist a terminal startup error", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		execution.startErr = attachments.ErrInvalidAttachment
		assign(map[string]string{"model-key": "secret"})
		storageError := errors.New("database unavailable")
		w = runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events,
			Service:   &failureServiceProbe{RunService: service, failureErr: storageError},
			Execution: execution, Finalizer: finalizer, Logger: logger.NewLoggerWithWriter(workerLog),
		})
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).To(MatchError(storageError))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
	})

	DescribeTable("does not relaunch an absent runner with saved checkpoint progress", func(status models.RunConditionStatus, reason string) {
		execution.child.Phase = runnerprocess.PhaseAbsent
		run := models.Run{
			ID:   "checkpoint-run",
			Spec: models.RunSpec{CheckpointEnabled: true},
			Status: models.RunStatus{
				RunAttempt: 2,
				Conditions: []models.RunCondition{{
					Type: models.RunCheckpointReadyCondition, Status: status,
					ObservedRunAttempt: 2, Reason: reason,
				}},
			},
		}
		_, _, err := store.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())

		result, err := w.Execute(ctx, runworker.RunOperand{ID: run.ID})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeFalse())
		Expect(execution.started).To(BeEmpty())
		Expect(finalizer.finalized).To(BeEmpty())
		saved, err := store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Status.RunAttempt).To(Equal(run.Status.RunAttempt))
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		if status == models.RunConditionTrue {
			Expect(captured).To(BeEmpty())
		} else {
			Expect(captured).To(Equal([]string{run.ID}))
			Expect(saved.Status.Checkpoint).To(Equal(&models.RunCheckpoint{
				Path: "/axernel/state/checkpoints/checkpoint-run.tar.gz", SizeBytes: 100,
			}))
		}
	}, Entry("pending", models.RunConditionFalse, models.RunCheckpointPendingReason),
		Entry("capturing", models.RunConditionFalse, models.RunCheckpointCapturingReason),
		Entry("failed capture", models.RunConditionFalse, models.RunCheckpointCaptureFailedReason),
		Entry("captured", models.RunConditionTrue, models.RunCheckpointCapturedReason))

	It("retries failed checkpoint capture without allocating another runner attempt", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		run := models.Run{
			ID: "checkpoint-run", Spec: models.RunSpec{CheckpointEnabled: true},
			Status: models.RunStatus{RunAttempt: 2},
		}
		_, _, err := store.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
		Expect(service.RecordCheckpointNotReady(ctx, run.ID, 2, models.RunCheckpointPendingReason, "Pending.")).To(Succeed())
		captureErr = errors.New("checkpoint disk unavailable")

		_, err = w.Execute(ctx, runworker.RunOperand{ID: run.ID})
		Expect(errors.Is(err, captureErr)).To(BeTrue())
		saved, err := store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		condition := models.FindStatusCondition(saved.Status.Conditions, models.RunCheckpointReadyCondition)
		Expect(condition.Reason).To(Equal(models.RunCheckpointCaptureFailedReason))
		Expect(condition.Message).To(Equal(captureErr.Error()))
		Expect(condition.Status).To(Equal(models.RunConditionFalse))
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		Expect(saved.Status.Failure).To(BeNil())

		captureErr = nil
		_, err = w.Execute(ctx, runworker.RunOperand{ID: run.ID})
		Expect(err).NotTo(HaveOccurred())
		saved, err = store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Status.IsConditionTrue(models.RunCheckpointReadyCondition)).To(BeTrue())
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		Expect(saved.Status.RunAttempt).To(Equal(2))
		Expect(execution.started).To(BeEmpty())
		Expect(captured).To(Equal([]string{run.ID, run.ID}))

		_, err = w.Execute(ctx, runworker.RunOperand{ID: run.ID})
		Expect(err).NotTo(HaveOccurred())
		Expect(captured).To(HaveLen(2))
	})

	It("captures after exited-runner finalization records checkpoint pending", func() {
		execution.child = runnerprocess.State{Phase: runnerprocess.PhaseExited, RunAttempt: 2}
		run := models.Run{
			ID: "checkpoint-run", Spec: models.RunSpec{CheckpointEnabled: true},
			Status: models.RunStatus{RunAttempt: 2},
		}
		_, _, err := store.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
		finalizer.onFinalize = func(run models.Run) {
			Expect(service.RecordCheckpointNotReady(ctx, run.ID, 2, models.RunCheckpointPendingReason, "Pending.")).To(Succeed())
		}

		_, err = w.Execute(ctx, runworker.RunOperand{ID: run.ID})
		Expect(err).NotTo(HaveOccurred())
		Expect(finalizer.finalized).To(HaveLen(1))
		Expect(captured).To(Equal([]string{run.ID}))
		Expect(execution.started).To(BeEmpty())
		saved, err := store.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
	})

	It("consumes the allocated attempt even when launch fails", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		execution.startErr = errors.New("runner could not start")
		assign(map[string]string{"model-key": "secret"})

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).To(MatchError(execution.startErr))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(1))
		Expect(execution.started[0].Status.RunAttempt).To(Equal(1))

		execution.startErr = nil
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started[1].Status.RunAttempt).To(Equal(2))
		condition := models.FindStatusCondition(execution.started[1].Status.Conditions, models.RunAwaitingCredentialsCondition)
		Expect(condition).NotTo(BeNil())
		Expect(condition.Status).To(Equal(models.RunConditionFalse))
		Expect(condition.ObservedRunAttempt).To(Equal(2))
	})

	It("reports a stopped manager so the backend can retry the assignment", func() {
		manager.Stop()
		_, _, err := service.Assign(ctx, "run-1", models.RunAssignment{
			Spec:        models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}, Limits: models.RunLimits{DeadlineAt: deadline}},
			Credentials: map[string]string{"model-key": "secret"},
		})
		Expect(err).To(MatchError("worker manager is stopped"))
	})

	It("starts another attempt without recovering a session from saved events", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		assign(map[string]string{"model-key": "secret"})
		sessionID := "session-1"
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1,
				Timestamp: time.Now(), Type: models.RunnerEventSessionReady,
			},
			SessionID: &sessionID,
		})).To(Succeed())

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(HaveLen(1))
		Expect(execution.started[0].Status.SessionID).To(BeNil())
		Expect(execution.started[0].Status.RunAttempt).To(Equal(1))
	})

	It("fails after five failed launches without allocating a sixth attempt", func() {
		assign(map[string]string{"model-key": "secret"})
		execution.child.Phase = runnerprocess.PhaseAbsent
		execution.startErr = errors.New("launch failed")
		for attempt := 1; attempt <= 5; attempt++ {
			_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
			Expect(err).To(MatchError(execution.startErr))
			Expect(execution.started[attempt-1].Status.RunAttempt).To(Equal(attempt))
		}

		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeFalse())
		Expect(result.RequeueAfter).To(BeZero())
		Expect(execution.started).To(HaveLen(5))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(5))
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
		Expect(run.Status.Failure.Code).To(Equal(models.RunFailureAttemptsExhausted))
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(HaveLen(5))
	})

	DescribeTable("handles the fifth exited attempt before considering another launch",
		func(retry bool) {
			assign(map[string]string{"model-key": "secret"})
			for range 5 {
				_, err := service.AllocateRunAttempt(ctx, "run-1")
				Expect(err).NotTo(HaveOccurred())
			}
			execution.child = runnerprocess.State{Phase: runnerprocess.PhaseExited, RunAttempt: 5}
			finalizer.retry = retry
			if !retry {
				finalizer.onFinalize = func(run models.Run) {
					Expect(service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)).To(Succeed())
				}
			}

			_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})

			Expect(err).NotTo(HaveOccurred())
			Expect(finalizer.finalized).To(HaveLen(1))
			Expect(execution.started).To(BeEmpty())
			run, err := store.Get(ctx, "run-1")
			Expect(err).NotTo(HaveOccurred())
			Expect(run.Status.RunAttempt).To(Equal(5))
			Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
			Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(Equal(retry))
		},
		Entry("finalization completed", false),
		Entry("finalizer requests retry", true),
	)

	It("returns a persistence error when recording attempt exhaustion fails", func() {
		for range 5 {
			_, err := service.AllocateRunAttempt(ctx, "run-1")
			Expect(err).NotTo(HaveOccurred())
		}
		failure := errors.New("status write failed")
		failingService := &failureServiceProbe{RunService: service, failureErr: failure}
		w = runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: failingService,
			Execution: execution, Finalizer: finalizer, Logger: logger.NewLoggerWithWriter(workerLog),
		})
		execution.child.Phase = runnerprocess.PhaseAbsent

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})

		Expect(err).To(MatchError(failure))
		Expect(execution.started).To(BeEmpty())
	})

	It("starts another attempt using startup facts saved before the child exited", func() {
		assign(map[string]string{"model-key": "secret"})
		execution.child.Phase = runnerprocess.PhaseExited
		finalizer.retry = true
		sessionID := "saved-session"
		for i, eventType := range []models.RunnerEventType{models.RunnerEventSessionReady, models.RunnerEventExecutionStarted} {
			Expect(events.AppendEvent(ctx, &models.RunnerProgressEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "run-1", RunAttempt: 0, Sequence: uint64(i + 1), Timestamp: time.Now(), Type: eventType},
				SessionID:           &sessionID,
			})).To(Succeed())
		}

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})

		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(HaveLen(1))
		Expect(execution.started[0].Status.RunAttempt).To(Equal(1))
		Expect(execution.sessions[0]).To(Equal(strandsrequest.Session{ID: &sessionID, ResumeInterrupted: true}))
	})

	It("retries a failed replacement launch without reusing the previous process observation", func() {
		assign(map[string]string{"model-key": "secret"})
		Expect(service.RecordSessionID(ctx, "run-1", "saved-session")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", time.Now())).To(Succeed())
		execution.child.Phase = runnerprocess.PhaseExited
		finalizer.retry = true
		execution.startErr = errors.New("launch failed")

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).To(MatchError(execution.startErr))
		execution.startErr = nil
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})

		Expect(err).NotTo(HaveOccurred())
		Expect(finalizer.finalized).To(HaveLen(1))
		Expect(execution.started).To(HaveLen(2))
		Expect(execution.started[1].Status.RunAttempt).To(Equal(2))
		Expect(execution.sessions[1].ResumeInterrupted).To(BeTrue())
	})

	It("does not launch a replacement when finalization returns a storage error", func() {
		assign(map[string]string{"model-key": "secret"})
		execution.child.Phase = runnerprocess.PhaseExited
		finalizer.err = errors.New("storage unavailable")

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})

		Expect(err).To(MatchError(finalizer.err))
		Expect(execution.started).To(BeEmpty())
	})

	It("finalizes an exited child with no startup events without waiting", func() {
		execution.child.Phase = runnerprocess.PhaseExited
		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeFalse())
		Expect(result.RequeueAfter).To(BeZero())
		Expect(execution.started).To(BeEmpty())
		Expect(finalizer.finalized).To(HaveLen(1))
		Expect(finalizer.finalized[0]).To(Equal(runnerprocess.ProcessObservation{}))
	})

	It("records saved startup facts before finalizing a fast child", func() {
		execution.child.Phase = runnerprocess.PhaseExited
		var finalizedRun models.Run
		finalizer.onFinalize = func(run models.Run) { finalizedRun = run }
		sessionID := "session-1"
		at := time.Now().UTC()
		for _, eventType := range []models.RunnerEventType{models.RunnerEventSessionReady, models.RunnerEventExecutionStarted} {
			Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "run-1", Type: eventType, Timestamp: at},
				SessionID:           &sessionID,
			})).To(Succeed())
		}
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(finalizer.finalized).To(HaveLen(1))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.SessionID).To(HaveValue(Equal(sessionID)))
		Expect(run.Status.StartedAt).To(HaveValue(BeTemporally("==", at)))
		Expect(finalizedRun.Status).To(Equal(run.Status))
	})

	It("returns a persistence error so a permanent failure can be recorded on retry", func() {
		execution.child.Phase = runnerprocess.PhaseRunning
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "run-1", Type: models.RunnerEventSessionReady},
		})).To(Succeed())
		failingService := &failureServiceProbe{RunService: service, failureErr: errors.New("database unavailable")}
		w = runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: failingService,
			Execution: execution, Finalizer: finalizer, Logger: logger.NewLoggerWithWriter(workerLog),
		})
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(errors.Is(err, failingService.failureErr)).To(BeTrue())
		Expect(execution.stopped).To(BeEmpty())
		failingService.failureErr = nil
		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeTrue())
		Expect(execution.stopped).To(BeEmpty())
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.stopped).To(HaveLen(1))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
	})

	It("records a malformed event as failed and stops the child on the next reconciliation", func() {
		execution.child.Phase = runnerprocess.PhaseRunning
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1,
				Timestamp: time.Now(), Type: models.RunnerEventSessionReady,
			},
		})).To(Succeed())

		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeTrue())
		Expect(execution.stopped).To(BeEmpty())
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.stopped).To(Equal([]string{"run-1"}))
		Expect(finalizer.finalized).To(BeEmpty())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
		Expect(run.Status.Failure).NotTo(BeNil())
		Expect(run.Status.Failure.Code).To(Equal(models.RunFailureRunnerProtocol))
		condition := models.FindStatusCondition(run.Status.Conditions, models.RunFailedCondition)
		Expect(condition).NotTo(BeNil())
		Expect(condition.Status).To(Equal(models.RunConditionTrue))
		Expect(condition.ObservedRunAttempt).To(Equal(run.Status.RunAttempt))
		Expect(workerLog.String()).To(ContainSubstring("runner protocol failure"))
	})

	It("retries a failed stop without overwriting the saved failure or launching again", func() {
		execution.child.Phase = runnerprocess.PhaseRunning
		execution.stopErr = errors.New("stop unavailable")
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "run-1", Type: models.RunnerEventSessionReady},
		})).To(Succeed())
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).To(MatchError(execution.stopErr))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
		failure := run.Status.Failure

		execution.stopErr = nil
		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeFalse())
		Expect(result.RequeueAfter).To(BeZero())
		Expect(execution.stopped).To(HaveLen(2))
		execution.child.Phase = runnerprocess.PhaseAbsent
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(BeEmpty())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Failure).To(Equal(failure))
		Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeTrue())
	})

	It("ignores a failed condition belonging to an older attempt", func() {
		execution.child.Phase = runnerprocess.PhaseRunning
		_, err := service.AllocateRunAttempt(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		_, err = service.AllocateRunAttempt(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(service.RecordFailure(ctx, "run-1", 1, models.RunFailure{
			Code: models.RunFailureRunnerProtocol, Message: "previous attempt failed",
		})).To(Succeed())
		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.RequeueAfter).To(Equal(30 * time.Second))
		Expect(execution.stopped).To(BeEmpty())
		Expect(finalizer.finalized).To(BeEmpty())
	})

	It("projects only the current attempt and remains stable on repeated reconciliation", func() {
		execution.child.Phase = runnerprocess.PhaseRunning
		_, err := service.AllocateRunAttempt(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		_, err = service.AllocateRunAttempt(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		at := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
		sessionID := "session-1"
		Expect(service.RecordSessionID(ctx, "run-1", sessionID)).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", at)).To(Succeed())
		for _, attempt := range []int{1, 2} {
			for _, eventType := range []models.RunnerEventType{models.RunnerEventSessionReady, models.RunnerEventExecutionStarted} {
				Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
					RunnerEventEnvelope: models.RunnerEventEnvelope{
						RunID: "run-1", RunAttempt: attempt, Type: eventType,
						Timestamp: at.Add(time.Duration(attempt) * time.Minute),
					},
					SessionID: &sessionID,
				})).To(Succeed())
			}
		}
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(*run.Status.StartedAt).To(BeTemporally("==", at.Add(2*time.Minute)))
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		repeated, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(repeated.Status).To(Equal(run.Status))
	})

	It("passes an already-recorded protocol failure to finalization after the child exits", func() {
		var finalizedRun models.Run
		finalizer.onFinalize = func(run models.Run) { finalizedRun = run }
		execution.child.Phase = runnerprocess.PhaseRunning
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1,
				Timestamp: time.Now(), Type: models.RunnerEventSessionReady,
			},
		})).To(Succeed())

		result, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Requeue).To(BeTrue())
		Expect(finalizer.finalized).To(BeEmpty())
		execution.child.Phase = runnerprocess.PhaseExited
		execution.child.Observation.ExitError = errors.New("signal: killed")
		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(finalizer.finalized).To(HaveLen(1))
		Expect(finalizer.finalized[0]).To(Equal(execution.child.Observation))
		Expect(finalizedRun.Status.Failure).NotTo(BeNil())
		Expect(finalizedRun.Status.Failure.Message).To(ContainSubstring("session.ready has no session ID"))
	})
})

type executionProbe struct {
	sessions    []strandsrequest.Session
	child       runnerprocess.State
	startErr    error
	stopErr     error
	started     []models.Run
	credentials []map[string]string
	stopped     []string
}

type failureServiceProbe struct {
	services.RunService
	failureErr error
}

func (p *failureServiceProbe) RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error {
	if p.failureErr != nil {
		return p.failureErr
	}
	return p.RunService.RecordFailure(ctx, runID, runAttempt, failure)
}

func (p *failureServiceProbe) RecordCompletedWithFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error {
	if p.failureErr != nil {
		return p.failureErr
	}
	return p.RunService.RecordCompletedWithFailure(ctx, runID, runAttempt, failure)
}

func (p *executionProbe) Inspect(_ context.Context, _ string, runAttempt int) (runnerprocess.State, error) {
	if p.child.Phase == runnerprocess.PhaseExited && p.child.RunAttempt < runAttempt {
		return runnerprocess.State{Phase: runnerprocess.PhaseAbsent}, nil
	}
	return p.child, nil
}

func (p *executionProbe) Start(_ context.Context, run models.Run, credentials map[string]string, session strandsrequest.Session) error {
	p.started = append(p.started, run)
	p.sessions = append(p.sessions, session)
	p.credentials = append(p.credentials, credentials)
	return p.startErr
}

func (p *executionProbe) Stop(_ context.Context, runID string) error {
	p.stopped = append(p.stopped, runID)
	return p.stopErr
}

type finalizerProbe struct {
	retry      bool
	err        error
	finalized  []runnerprocess.ProcessObservation
	onFinalize func(models.Run)
}

type checkpointerFunc func(context.Context, string) (models.RunCheckpoint, error)

func (f checkpointerFunc) Capture(ctx context.Context, runID string) (models.RunCheckpoint, error) {
	return f(ctx, runID)
}

func (p *finalizerProbe) Finalize(_ context.Context, run models.Run, observation runnerprocess.ProcessObservation) (bool, error) {
	p.finalized = append(p.finalized, observation)
	if p.onFinalize != nil {
		p.onFinalize(run)
	}
	return p.retry, p.err
}
