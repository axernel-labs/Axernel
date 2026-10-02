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
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
)

var errRunnerProtocol = errors.New("runner protocol failure")

type RunOperand struct {
	ID string
}

type RunService interface {
	Get(ctx context.Context, runID string) (models.Run, error)
	Credentials(runID string) (map[string]string, bool)
	RecordSessionID(ctx context.Context, runID, sessionID string) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	RecordCredentialsUnavailable(ctx context.Context, runID string) error
	AllocateRunAttempt(ctx context.Context, runID string) (models.Run, error)
	RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
}

type RunWorkerSpec struct {
	RunsStore stores.RunStore
	Events    stores.RunEventStore
	Service   RunService
	Execution RunExecution
	Finalizer RunFinalizer
	Logger    logger.Logger
}

// RunWorker reconciles a saved run with its child process and runner events.
type RunWorker struct {
	worker.BaseWorker
	runsStore stores.RunStore
	events    stores.RunEventStore
	service   RunService
	execution RunExecution
	finalizer RunFinalizer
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
		finalizer:  spec.Finalizer,
		logger:     spec.Logger,
	}
}

func (w *RunWorker) Interval() time.Duration {
	return 30 * time.Second
}

func (w *RunWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	ids, err := w.runsStore.ListUnfinishedRunIDs(ctx)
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

	var result worker.Result

	switch harnessRunner.Phase {
	case runnerprocess.PhaseAbsent:
		result, err = w.reconcileAbsentRunner(ctx, run)
	case runnerprocess.PhaseRunning:
		result, err = w.reconcileRunningRunner(ctx, run)
	case runnerprocess.PhaseExited:
		result, err = w.reconcileExitedRunner(ctx, run, harnessRunner.Observation)
	default:
		err = fmt.Errorf("run %s: unrecognized harness runner phase %q", run.ID, harnessRunner.Phase)
	}
	if errors.Is(err, errRunnerProtocol) {
		if failureErr := w.recordProtocolFailure(ctx, run, err); failureErr != nil {
			return worker.Result{}, failureErr
		}
		return worker.Result{Requeue: true}, nil
	}
	return result, err
}

func (w *RunWorker) reconcileRunningRunner(ctx context.Context, run models.Run) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunFailedCondition) {
		return worker.Result{}, w.execution.Stop(ctx, run.ID)
	}
	startupRecorded, err := w.recordSavedStartupFacts(ctx, run)
	if err != nil {
		return worker.Result{}, err
	}
	if !startupRecorded {
		return worker.Result{RequeueAfter: 30 * time.Second}, nil
	}
	return worker.Result{}, nil
}

func (w *RunWorker) reconcileExitedRunner(ctx context.Context, run models.Run, observation runnerprocess.ProcessObservation) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunCompletedCondition) {
		return worker.Result{}, nil
	}
	if run.Status.IsConditionTrue(models.RunFailedCondition) {
		if run.Status.Failure != nil {
			observation.EventCaptureError = errors.Join(observation.EventCaptureError, errors.New(run.Status.Failure.Message))
		}
		return worker.Result{}, w.finalizer.Finalize(ctx, run, observation)
	}
	// If the runner process exits before the startup facts are recorded, we need to record it before finalizing
	// so that the run has the session ID in the status.
	if _, err := w.recordSavedStartupFacts(ctx, run); err != nil {
		return worker.Result{}, err
	}
	run, err := w.service.Get(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("reload run %s before finalizing: %w", run.ID, err)
	}
	return worker.Result{}, w.finalizer.Finalize(ctx, run, observation)
}

// Records available startup facts; the result says whether both events were present.
func (w *RunWorker) recordSavedStartupFacts(ctx context.Context, run models.Run) (bool, error) {
	sessionReady, err := w.events.FirstSessionReadyEvent(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return false, fmt.Errorf("read session.ready for run %s: %w", run.ID, err)
	}
	if sessionReady != nil {
		if sessionReady.SessionID == nil {
			return false, fmt.Errorf("%w: run %s: session.ready has no session ID", errRunnerProtocol, run.ID)
		}
		if err := w.service.RecordSessionID(ctx, run.ID, *sessionReady.SessionID); err != nil {
			if errors.Is(err, models.ErrInvalidSessionID) || errors.Is(err, models.ErrSessionMismatch) {
				return false, fmt.Errorf("%w: record session for run %s: %w", errRunnerProtocol, run.ID, err)
			}
			return false, fmt.Errorf("record session for run %s: %w", run.ID, err)
		}
	}
	started, err := w.events.FirstExecutionStartedEvent(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return false, fmt.Errorf("read execution.started for run %s: %w", run.ID, err)
	}
	if started != nil {
		if err := w.service.RecordExecutionStarted(ctx, run.ID, started.Timestamp); err != nil {
			return false, fmt.Errorf("record execution start for run %s: %w", run.ID, err)
		}
	}
	return sessionReady != nil && started != nil, nil
}

func (w *RunWorker) reconcileAbsentRunner(ctx context.Context, run models.Run) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunCompletedCondition) || run.Status.IsConditionTrue(models.RunFailedCondition) {
		return worker.Result{}, nil
	}
	credentials, found := w.service.Credentials(run.ID)
	if !found {
		if err := w.service.RecordCredentialsUnavailable(ctx, run.ID); err != nil {
			return worker.Result{}, fmt.Errorf("record unavailable credentials for run %s: %w", run.ID, err)
		}
		w.logger.WithField("run_id", run.ID).Warn(ctx, "run is waiting for a repeated assignment with credentials")
		return worker.Result{RequeueAfter: 30 * time.Second}, nil
	}
	session, err := sessionForRun(run)
	if err != nil {
		return worker.Result{}, err
	}
	run, err = w.service.AllocateRunAttempt(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("allocate run attempt for run %s: %w", run.ID, err)
	}
	return worker.Result{}, w.execution.Start(ctx, run, credentials, session)
}

func (w *RunWorker) recordProtocolFailure(ctx context.Context, run models.Run, cause error) error {
	failure := models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: cause.Error()}
	if err := w.service.RecordFailure(ctx, run.ID, run.Status.RunAttempt, failure); err != nil {
		return fmt.Errorf("record failure for run %s: %w", run.ID, err)
	}
	w.logger.WithField("run_id", run.ID).Error(ctx, "runner protocol failure: %v", cause)
	return nil
}

func sessionForRun(run models.Run) (strandsrequest.Session, error) {
	if !hasAcknowledgedExecution(run.Status) {
		return strandsrequest.Session{
			ID:                run.Spec.SessionID,
			ResumeInterrupted: false,
		}, nil
	}
	// If execution was acknowledged, but the session ID is missing, its an inconsistent state.
	if run.Status.SessionID == nil {
		return strandsrequest.Session{}, fmt.Errorf(
			"%w: run %s acknowledged execution without a session ID",
			errRunnerProtocol, run.ID,
		)
	}
	// If execution was acknowledged, and the session ID is present, we can resume the run.
	return strandsrequest.Session{
		ID:                run.Status.SessionID,
		ResumeInterrupted: true,
	}, nil
}

// An earlier attempt's acknowledgment remains valid.
func hasAcknowledgedExecution(status models.RunStatus) bool {
	condition := models.FindStatusCondition(status.Conditions, models.RunExecutionStartedCondition)
	return condition != nil && condition.Status == models.RunConditionTrue
}
