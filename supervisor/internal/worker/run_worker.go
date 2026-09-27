package runworker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

var errRunnerProtocol = errors.New("runner protocol failure")

type RunOperand struct {
	ID string
}

// RunWorker reconciles a saved run with its child process and runner events.
type RunWorker struct {
	worker.BaseWorker
	runsStore stores.RunStore
	events    stores.RunEventStore
	service   services.RunService
	execution RunExecution
	outcome   RunOutcome
}

var _ worker.Worker = (*RunWorker)(nil)

func NewRunWorker(runsStore stores.RunStore, events stores.RunEventStore, service services.RunService, execution RunExecution, outcome RunOutcome) *RunWorker {
	return &RunWorker{
		BaseWorker: worker.NewBaseWorker("runs"),
		runsStore:  runsStore,
		events:     events,
		service:    service,
		execution:  execution,
		outcome:    outcome,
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
	child, err := w.execution.Inspect(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("inspect child for run %s: %w", run.ID, err)
	}

	if err := w.reconcileSavedEvents(ctx, run.ID); err != nil {
		if errors.Is(err, errRunnerProtocol) {
			return worker.Result{}, w.reconcileProtocolFailure(ctx, run, child, err)
		}
		return worker.Result{}, err
	}
	run, err = w.service.Get(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("reload run %s: %w", runID, err)
	}

	switch child.Phase {
	case runnerprocess.PhaseAbsent:
		err = w.reconcileAbsentChild(ctx, run)
	case runnerprocess.PhaseRunning:
		// Saved events have already brought status up to date.
	case runnerprocess.PhaseExited:
		err = w.outcome.Finalize(ctx, run, child.Observation)
	default:
		err = fmt.Errorf("run %s: unrecognized child phase %q", run.ID, child.Phase)
	}
	return worker.Result{}, err
}

func (w *RunWorker) reconcileSavedEvents(ctx context.Context, runID string) error {
	if err := w.reconcileSessionReady(ctx, runID); err != nil {
		return err
	}
	return w.reconcileExecutionStarted(ctx, runID)
}

func (w *RunWorker) reconcileAbsentChild(ctx context.Context, run models.Run) error {
	if run.Status.Phase == models.RunCompleted {
		return nil
	}
	return w.execution.Start(ctx, run)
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

func (w *RunWorker) reconcileSessionReady(ctx context.Context, runID string) error {
	event, err := w.events.FirstSessionReadyEvent(ctx, runID)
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
		if errors.Is(err, services.ErrInvalidSessionID) || errors.Is(err, services.ErrSessionMismatch) || errors.Is(err, stores.ErrInvalidTransition) {
			return fmt.Errorf("%w: record session for run %s: %w", errRunnerProtocol, runID, err)
		}
		return fmt.Errorf("record session for run %s: %w", runID, err)
	}
	return nil
}

func (w *RunWorker) reconcileExecutionStarted(ctx context.Context, runID string) error {
	event, err := w.events.FirstExecutionStartedEvent(ctx, runID)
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
