package runworker_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/worker/workermanager"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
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
			ID: "run-1", Status: models.RunStatus{Phase: models.RunPreparing},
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
		service := services.NewRunService(store, manager)
		w := runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: service,
			Execution: &executionProbe{child: runnerprocess.State{Phase: runnerprocess.PhaseRunning}},
			Outcome:   &outcomeProbe{},
			Logger:    logger.NewLoggerWithWriter(io.Discard),
		})
		Expect(manager.RegisterWorker(w, runworker.RunOperand{})).To(Succeed())
		Expect(manager.Start()).To(Succeed())
		DeferCleanup(manager.Stop)

		Eventually(func(g Gomega) {
			run, err := store.Get(ctx, "run-1")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.Phase).To(Equal(models.RunRunning))
			g.Expect(run.Status.SessionID).NotTo(BeNil())
			g.Expect(*run.Status.SessionID).To(Equal(sessionID))
			g.Expect(run.Status.StartedAt).NotTo(BeNil())
			g.Expect(*run.Status.StartedAt).To(BeTemporally("==", startedAt))
		}, 5*time.Second).Should(Succeed())

		_, err = w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Phase).To(Equal(models.RunRunning))
		Expect(*run.Status.SessionID).To(Equal(sessionID))
		Expect(*run.Status.StartedAt).To(BeTemporally("==", startedAt))
	})
})

var _ = Describe("reconciling child state", func() {
	var (
		ctx       context.Context
		store     *sqlite.Store
		events    *sqlite.RunEventStore
		execution *executionProbe
		outcome   *outcomeProbe
		service   services.RunService
		manager   *workermanager.WorkerManager
		workerLog *bytes.Buffer
		w         *runworker.RunWorker
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Spec: models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}},
			Status: models.RunStatus{Phase: models.RunPreparing},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		events = sqlite.NewRunEventStore(store)
		execution = &executionProbe{}
		outcome = &outcomeProbe{}
		manager = workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: 1, Logger: logger.NewLoggerWithWriter(io.Discard),
		})
		DeferCleanup(manager.Stop)
		service = services.NewRunService(store, manager)
		workerLog = &bytes.Buffer{}
		w = runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: service,
			Execution: execution, Outcome: outcome,
			Logger: logger.NewLoggerWithWriter(workerLog),
		})
		Expect(manager.RegisterWorker(w, runworker.RunOperand{})).To(Succeed())
	})

	assign := func(credentials map[string]string) {
		_, _, err := service.Assign(ctx, "run-1", models.RunAssignment{
			Spec:        models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}},
			Credentials: credentials,
		})
		Expect(err).NotTo(HaveOccurred())
	}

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
		Expect(run.Status.Conditions[0].Type).To(Equal(models.RunAwaitingCredentials))
		Expect(run.Status.Conditions[0].Status).To(Equal(models.RunConditionTrue))
		Expect(run.Status.RunAttempt).To(Equal(0))

		assign(map[string]string{"model-key": "secret"})
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions[0].Status).To(Equal(models.RunConditionFalse))
	})

	It("preserves a previously running phase while waiting for credentials", func() {
		startedAt := time.Date(2026, 9, 28, 8, 0, 0, 0, time.UTC)
		Expect(service.RecordSessionReady(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", startedAt)).To(Succeed())
		execution.child.Phase = runnerprocess.PhaseAbsent

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Phase).To(Equal(models.RunRunning))
		Expect(run.Status.Conditions).To(HaveLen(1))
		Expect(run.Status.Conditions[0].Status).To(Equal(models.RunConditionTrue))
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
		condition := models.FindStatusCondition(execution.started[0].Status.Conditions, models.RunAwaitingCredentials)
		Expect(condition).NotTo(BeNil())
		Expect(condition.Status).To(Equal(models.RunConditionFalse))
		Expect(condition.ObservedRunAttempt).To(Equal(1))
		Expect(execution.credentials).To(Equal([]map[string]string{{"model-key": "secret"}}))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(1))
		Expect(w.WorkQueue().Len()).To(Equal(1))
		Expect(outcome.finalized).To(BeEmpty())
	})

	It("uses refreshed credentials from an identical assignment", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		assign(map[string]string{"model-key": "old-secret"})
		assign(map[string]string{"model-key": "new-secret"})

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.credentials).To(Equal([]map[string]string{{"model-key": "new-secret"}}))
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
		condition := models.FindStatusCondition(execution.started[1].Status.Conditions, models.RunAwaitingCredentials)
		Expect(condition).NotTo(BeNil())
		Expect(condition.Status).To(Equal(models.RunConditionFalse))
		Expect(condition.ObservedRunAttempt).To(Equal(2))
	})

	It("reports a stopped manager so the backend can retry the assignment", func() {
		manager.Stop()
		_, _, err := service.Assign(ctx, "run-1", models.RunAssignment{
			Spec:        models.RunSpec{Model: models.ModelSpec{CredentialRef: "model-key"}},
			Credentials: map[string]string{"model-key": "secret"},
		})
		Expect(err).To(MatchError("worker manager is stopped"))
	})

	It("passes the projected session to an absent child's start", func() {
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
		Expect(execution.started[0].Status.SessionID).To(Equal(&sessionID))
	})

	It("finalizes an exited child", func() {
		execution.child.Phase = runnerprocess.PhaseExited
		execution.child.Observation.TerminalStatus = models.RunnerExecutionCompleted
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(BeEmpty())
		Expect(outcome.finalized).To(HaveLen(1))
		Expect(outcome.finalized[0].TerminalStatus).To(Equal(models.RunnerExecutionCompleted))
	})

	It("requests a stop when a running child emitted a malformed session event", func() {
		execution.child.Phase = runnerprocess.PhaseRunning
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1,
				Timestamp: time.Now(), Type: models.RunnerEventSessionReady,
			},
		})).To(Succeed())

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.stopped).To(Equal([]string{"run-1"}))
		Expect(outcome.finalized).To(BeEmpty())
	})

	It("passes a malformed session event to finalization after the child exits", func() {
		execution.child.Phase = runnerprocess.PhaseExited
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1,
				Timestamp: time.Now(), Type: models.RunnerEventSessionReady,
			},
		})).To(Succeed())

		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.finalized).To(HaveLen(1))
		Expect(outcome.finalized[0].EventError).To(MatchError(ContainSubstring("session.ready has no session ID")))
	})
})

type executionProbe struct {
	child       runnerprocess.State
	startErr    error
	started     []models.Run
	credentials []map[string]string
	stopped     []string
}

func (p *executionProbe) Inspect(context.Context, string) (runnerprocess.State, error) {
	return p.child, nil
}

func (p *executionProbe) Start(_ context.Context, run models.Run, credentials map[string]string) error {
	p.started = append(p.started, run)
	p.credentials = append(p.credentials, credentials)
	return p.startErr
}

func (p *executionProbe) Stop(_ context.Context, runID string) error {
	p.stopped = append(p.stopped, runID)
	return nil
}

type outcomeProbe struct {
	finalized []runnerprocess.Observation
}

func (p *outcomeProbe) Finalize(_ context.Context, _ models.Run, observation runnerprocess.Observation) error {
	p.finalized = append(p.finalized, observation)
	return nil
}
