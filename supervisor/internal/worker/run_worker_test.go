package runworker_test

import (
	"context"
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

		service := services.NewRunService(store)
		w := runworker.NewRunWorker(store, events, service, &executionProbe{child: runnerprocess.State{Phase: runnerprocess.PhaseRunning}}, &outcomeProbe{})
		manager := workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: 1, Logger: logger.NewLoggerWithWriter(io.Discard),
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
		w         *runworker.RunWorker
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{Phase: models.RunPreparing},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		events = sqlite.NewRunEventStore(store)
		execution = &executionProbe{}
		outcome = &outcomeProbe{}
		w = runworker.NewRunWorker(store, events, services.NewRunService(store), execution, outcome)
	})

	It("starts an absent child from the saved run", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
		_, err := w.Execute(ctx, runworker.RunOperand{ID: "run-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(execution.started).To(HaveLen(1))
		Expect(execution.started[0].ID).To(Equal("run-1"))
		Expect(outcome.finalized).To(BeEmpty())
	})

	It("passes the projected session to an absent child's start", func() {
		execution.child.Phase = runnerprocess.PhaseAbsent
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
	child   runnerprocess.State
	started []models.Run
	stopped []string
}

func (p *executionProbe) Inspect(context.Context, string) (runnerprocess.State, error) {
	return p.child, nil
}

func (p *executionProbe) Start(_ context.Context, run models.Run) error {
	p.started = append(p.started, run)
	return nil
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
