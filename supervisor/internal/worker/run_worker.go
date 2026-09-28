package runworker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

var errRunnerProtocol = errors.New("runner protocol failure")

type RunOperand struct {
	ID string
}

type RunService interface {
	Get(ctx context.Context, runID string) (models.Run, error)
	Credentials(runID string) (map[string]string, bool)
	RecordSessionReady(ctx context.Context, runID, sessionID string) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	MarkAwaitingCredentials(ctx context.Context, runID string) error
	ClearAwaitingCredentials(ctx context.Context, runID string) error
	RecordRunnerLaunched(ctx context.Context, runID string) error
}

type RunWorkerSpec struct {
	RunsStore stores.RunStore
	Events    stores.RunEventStore
	Service   RunService
	Execution RunExecution
	Outcome   RunOutcome
	Logger    logger.Logger
}

// RunWorker reconciles a saved run with its child process and runner events.
type RunWorker struct {
	worker.BaseWorker
	runsStore stores.RunStore
	events    stores.RunEventStore
	service   RunService
	execution RunExecution
	outcome   RunOutcome
	logger    logger.Logger
}

var _ worker.Worker = (*RunWorker)(nil)

func NewRunWorker(spec RunWorkerSpec) *RunWorker {
	return &RunWorker{
		BaseWorker: worker.NewBaseWorker("runs"),
		runsStore:  spec.RunsStore,
		events:     spec.Events,
		service:    spec.Service,
		execution:  spec.Execution,
		outcome:    spec.Outcome,
		logger:     spec.Logger,
	}
}

func (w *RunWorker) Interval() time.Duration {
	return 30 * time.Second
}

func (w *RunWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	ids, err := w.runsStore.ListActiveIDs(ctx)
	if err != nil {
		return nil, err
	}

	operands := make([]worker.Operand, 0, len(ids))
	for _, id := range ids {
		operands = append(operands, RunOperand{ID: id})
	}
	return operands, nil
}

func (w *RunWorker) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	runID := operand.(RunOperand).ID
	run, err := w.service.Get(ctx, runID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("load run %s: %w", runID, err)
	}
	harnessRunner, err := w.execution.Inspect(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("inspect child for run %s: %w", run.ID, err)
	}

	run, err = w.service.Get(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("reload run %s: %w", runID, err)
	}

	switch harnessRunner.Phase {
	case runnerprocess.PhaseAbsent:
		// The harness runner is absent, so we need to start it.
		err = w.reconcileHarnessRunnerAbsent(ctx, run)
	case runnerprocess.PhaseRunning:
		// The harness runner is running, so we need to check for the events and set the
		// status up to date and sessionID.
		err = w.reconcileHarnessRunnerRunning(ctx, run)
	case runnerprocess.PhaseExited:
		// The harness runner has exited, so we need to finalize the run.
		err = w.reconcileHarnessRunnerExited(ctx, run)
	default:
		err = fmt.Errorf("run %s: unrecognized harness runner phase %q", run.ID, harnessRunner.Phase)
	}
	return worker.Result{}, err
}

func (w *RunWorker) reconcileSavedEvents(ctx context.Context, runID string, runAttempt int) error {
	if err := w.reconcileSessionReady(ctx, runID, runAttempt); err != nil {
		return err
	}
	return w.reconcileExecutionStarted(ctx, runID, runAttempt)
}

func (w *RunWorker) reconcileHarnessRunnerAbsent(ctx context.Context, run models.Run) error {
	if run.Status.Phase == models.RunCompleted {
		return nil
	}
	credentials, found := w.service.Credentials(run.ID)
	if !found {
		if err := w.service.MarkAwaitingCredentials(ctx, run.ID); err != nil {
			return err
		}
		w.logger.WithField("run_id", run.ID).Warn(ctx, "run is waiting for a repeated assignment with credentials")
		return nil
	}
	if err := w.service.ClearAwaitingCredentials(ctx, run.ID); err != nil {
		return err
	}
	if err := w.execution.Start(ctx, run, credentials); err != nil {
		return err
	}
	return w.service.RecordRunnerLaunched(ctx, run.ID)
}

func (w *RunWorker) reconcileProtocolFailure(ctx context.Context, run models.Run, child runnerprocess.State, cause error) error {
	switch child.Phase {
	case runnerprocess.PhaseRunning:
		return w.execution.Stop(ctx, run.ID)
	case runnerprocess.PhaseAbsent, runnerprocess.PhaseExited:
		observation := child.Observation
		observation.EventError = errors.Join(observation.EventError, cause)
		return w.outcome.Finalize(ctx, run, observation)
	default:
		return fmt.Errorf("run %s: unrecognized child phase %q", run.ID, child.Phase)
	}
}

func (w *RunWorker) reconcileSessionReady(ctx context.Context, runID string, runAttempt int) error {
	event, err := w.events.FirstSessionReadyEvent(ctx, runID, runAttempt)
	if err != nil {
		return fmt.Errorf("read session.ready for run %s: %w", runID, err)
	}
	if event == nil {
		return nil
	}
	if event.SessionID == nil {
		return fmt.Errorf("%w: run %s: session.ready has no session ID", errRunnerProtocol, runID)
	}
	if err := w.service.RecordSessionReady(ctx, runID, *event.SessionID); err != nil {
		if errors.Is(err, models.ErrInvalidSessionID) || errors.Is(err, models.ErrSessionMismatch) || errors.Is(err, stores.ErrInvalidTransition) {
			return fmt.Errorf("%w: record session for run %s: %w", errRunnerProtocol, runID, err)
		}
		return fmt.Errorf("record session for run %s: %w", runID, err)
	}
	return nil
}

func (w *RunWorker) reconcileExecutionStarted(ctx context.Context, runID string, runAttempt int) error {
	event, err := w.events.FirstExecutionStartedEvent(ctx, runID, runAttempt)
	if err != nil {
		return fmt.Errorf("read execution.started for run %s: %w", runID, err)
	}
	if event == nil {
		return nil
	}
	if err := w.service.RecordExecutionStarted(ctx, runID, event.Timestamp); err != nil {
		if errors.Is(err, stores.ErrInvalidTransition) {
			return fmt.Errorf("%w: record execution start for run %s: %w", errRunnerProtocol, runID, err)
		}
		return fmt.Errorf("record execution start for run %s: %w", runID, err)
	}
	return nil
}
