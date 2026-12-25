package runworker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker"
	"github.com/axernel-labs/axernel/supervisor/internal/attachments"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/runnerprocess"
	"github.com/axernel-labs/axernel/supervisor/internal/runnerrequest"
	"github.com/axernel-labs/axernel/supervisor/internal/runoutcome"
	"github.com/axernel-labs/axernel/supervisor/internal/skills"
	"github.com/axernel-labs/axernel/supervisor/internal/stores"
)

const maxRunAttempts = 5

type RunWorkerSpec struct {
	RunsStore    stores.RunStore
	Events       stores.RunEventStore
	Service      RunService
	Execution    RunExecution
	Outcomes     RunOutcomeEvaluator
	Checkpointer RunCheckpointer
	Logger       logger.Logger
}

// RunWorker reconciles a saved run with its child process and runner events.
type RunWorker struct {
	worker.BaseWorker
	runsStore    stores.RunStore
	events       stores.RunEventStore
	service      RunService
	execution    RunExecution
	outcomes     RunOutcomeEvaluator
	checkpointer RunCheckpointer
	logger       logger.Logger
}

var _ worker.Worker = (*RunWorker)(nil)

func NewRunWorker(spec RunWorkerSpec) *RunWorker {
	return &RunWorker{
		BaseWorker:   worker.NewBaseWorker("runs"),
		runsStore:    spec.RunsStore,
		events:       spec.Events,
		service:      spec.Service,
		execution:    spec.Execution,
		outcomes:     spec.Outcomes,
		checkpointer: spec.Checkpointer,
		logger:       spec.Logger,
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

func (w *RunWorker) Execute(
	ctx context.Context,
	operand worker.Operand,
) (worker.Result, error) {
	runID := operand.(RunOperand).ID
	run, err := w.service.Get(ctx, runID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("load run %s: %w", runID, err)
	}

	result, err := w.reconcileRun(ctx, run)
	if err != nil {
		return w.handleReconcileError(ctx, run, err)
	}
	return result, nil
}

func (w *RunWorker) reconcileRun(
	ctx context.Context,
	run models.Run,
) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunCompletedCondition) {
		return worker.Result{}, nil
	}

	process, err := w.execution.Inspect(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return worker.Result{}, fmt.Errorf("inspect runner for run %s: %w", run.ID, err)
	}

	switch process.Phase {
	case runnerprocess.PhaseRunning:
		return w.reconcileRunningRunner(ctx, run)
	case runnerprocess.PhaseAbsent, runnerprocess.PhaseExited:
		return w.reconcileStoppedRunner(ctx, run, process)
	default:
		return worker.Result{}, fmt.Errorf("run %s: unexpected runner phase %q", run.ID, process.Phase)
	}
}

func (w *RunWorker) handleReconcileError(
	ctx context.Context,
	run models.Run,
	reconcileErr error,
) (worker.Result, error) {
	if errors.Is(reconcileErr, errRunnerProtocol) {
		reconcileErr = w.recordProtocolFailure(ctx, run, reconcileErr)
	}

	switch {
	case reconcileErr == nil:
		return worker.Result{Requeue: true}, nil
	case errors.Is(reconcileErr, stores.ErrCancellationRequested):
		return worker.Result{Requeue: true}, nil
	default:
		return worker.Result{}, reconcileErr
	}
}

func (w *RunWorker) reconcileRunningRunner(ctx context.Context, run models.Run) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunFailedCondition) {
		return worker.Result{}, w.execution.Stop(ctx, run.ID)
	}
	if run.Status.CancellationRequestedAt != nil {
		return worker.Result{}, w.execution.Stop(ctx, run.ID)
	}
	if isDeadlineExceeded(run) {
		if err := w.service.RecordFailure(ctx, run.ID, run.Status.RunAttempt, deadlineFailure(run)); err != nil {
			return worker.Result{}, err
		}
		return worker.Result{}, w.execution.Stop(ctx, run.ID)
	}
	startupRecorded, err := w.recordSavedStartupFacts(ctx, run)
	if err != nil {
		return worker.Result{}, err
	}
	if !startupRecorded {
		return worker.Result{RequeueAfter: retryDelayBeforeDeadline(run, 30*time.Second)}, nil
	}
	return worker.Result{RequeueAfter: delayUntilDeadline(run)}, nil
}

func (w *RunWorker) reconcileStoppedRunner(
	ctx context.Context,
	run models.Run,
	process runnerprocess.State,
) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunFailedCondition) {
		return worker.Result{}, w.service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
	}

	// The runner may have finished before cancellation was processed; preserve its saved outcome.
	outcome, err := w.outcomes.Evaluate(ctx, run, process.Observation)
	if err != nil {
		return worker.Result{}, err
	}
	// Preserve startup facts from a fast exit, or a saved outcome recovered after restart.
	if process.Phase == runnerprocess.PhaseExited || outcome.Kind == runoutcome.Accepted {
		if _, err := w.recordSavedStartupFacts(ctx, run); err != nil {
			return worker.Result{}, err
		}
		run, err = w.service.Get(ctx, run.ID)
		if err != nil {
			return worker.Result{}, fmt.Errorf("reload startup facts for run %s: %w", run.ID, err)
		}
	}

	switch outcome.Kind {
	case runoutcome.RetryRunner:
		// No outcome was recorded, so cancellation ends the run instead of starting another attempt.
		if run.Status.CancellationRequestedAt != nil {
			return worker.Result{}, w.service.RecordCompletedWithCancellation(
				ctx, run.ID, run.Status.RunAttempt,
			)
		}
		if run.Status.RunAttempt > 0 {
			fields := map[string]any{
				"run_id":                 run.ID,
				"run_attempt":            run.Status.RunAttempt,
				"process_phase":          process.Phase,
				"execution_acknowledged": hasAcknowledgedExecution(run.Status),
			}
			if err := process.Observation.ExitError; err != nil {
				fields["exit_error"] = err.Error()
			}
			w.logger.WithFields(fields).
				Warn(ctx, "runner stopped without a final event or accepted submission")
		}
		return w.startNextAttempt(ctx, run)
	case runoutcome.Failed:
		return worker.Result{}, w.service.RecordCompletedWithFailure(ctx, run.ID, run.Status.RunAttempt, *outcome.Failure)
	case runoutcome.Interrupted:
		return worker.Result{}, w.service.RecordCompletedWithInterruption(ctx, run.ID, run.Status.RunAttempt, outcome.Reason)
	case runoutcome.Accepted:
		return worker.Result{}, w.completeAcceptedRun(ctx, run)
	default:
		return worker.Result{}, fmt.Errorf("run %s: unsupported outcome %q", run.ID, outcome.Kind)
	}
}

func (w *RunWorker) completeAcceptedRun(ctx context.Context, run models.Run) error {
	if err := w.service.RecordExecutionCompleted(ctx, run.ID, run.Status.RunAttempt); err != nil {
		return err
	}
	if run.Spec.CaptureCheckpointArchive {
		if err := w.reconcileCheckpoint(ctx, run); err != nil {
			return err
		}
	}
	return w.service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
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

func (w *RunWorker) startNextAttempt(ctx context.Context, run models.Run) (worker.Result, error) {
	if isDeadlineExceeded(run) {
		return worker.Result{}, w.service.RecordCompletedWithFailure(ctx, run.ID, run.Status.RunAttempt, deadlineFailure(run))
	}

	if run.Status.RunAttempt >= maxRunAttempts {
		failure := models.RunFailure{
			Code:    models.RunFailureAttemptsExhausted,
			Message: fmt.Sprintf("Run exhausted its limit of %d attempts.", maxRunAttempts),
		}
		return worker.Result{}, w.service.RecordCompletedWithFailure(ctx, run.ID, run.Status.RunAttempt, failure)
	}

	credentials, found := w.service.Credentials(run.ID)
	if !found {
		if err := w.service.RecordCredentialsUnavailable(ctx, run.ID); err != nil {
			return worker.Result{}, fmt.Errorf("record unavailable credentials for run %s: %w", run.ID, err)
		}
		w.logger.WithField("run_id", run.ID).Warn(ctx, "run is waiting for a repeated assignment with credentials")
		return worker.Result{RequeueAfter: retryDelayBeforeDeadline(run, 30*time.Second)}, nil
	}
	session, err := sessionForRun(run)
	if err != nil {
		return worker.Result{}, err
	}
	run, err = w.service.AllocateRunAttempt(ctx, run.ID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("allocate run attempt for run %s: %w", run.ID, err)
	}
	if err := w.execution.Start(ctx, run, credentials, session); err != nil {
		return w.handleStartError(ctx, run, err)
	}
	return worker.Result{RequeueAfter: delayUntilDeadline(run)}, nil
}

func (w *RunWorker) handleStartError(ctx context.Context, run models.Run, err error) (worker.Result, error) {
	var failureCode models.RunFailureCode
	switch {
	case errors.Is(err, runnerprocess.ErrRunnerUnavailable):
		failureCode = models.RunFailureInitialization
	case errors.Is(err, attachments.ErrInvalidAttachment):
		failureCode = models.RunFailureAttachmentValidation
	case errors.Is(err, skills.ErrInvalidSkillSource),
		errors.Is(err, skills.ErrInstalledSkillsMissing):
		failureCode = models.RunFailureSkillResolution
	default:
		return worker.Result{}, err
	}
	failure := models.RunFailure{Code: failureCode, Message: err.Error()}
	return worker.Result{}, w.service.RecordCompletedWithFailure(ctx, run.ID, run.Status.RunAttempt, failure)
}

func (w *RunWorker) recordProtocolFailure(ctx context.Context, run models.Run, cause error) error {
	failure := models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: cause.Error()}
	if err := w.service.RecordFailure(ctx, run.ID, run.Status.RunAttempt, failure); err != nil {
		return fmt.Errorf("record failure for run %s: %w", run.ID, err)
	}
	w.logger.WithField("run_id", run.ID).Error(ctx, "runner protocol failure: %v", cause)
	return nil
}

func sessionForRun(run models.Run) (runnerrequest.Session, error) {
	if !hasAcknowledgedExecution(run.Status) {
		return runnerrequest.Session{
			ID:                run.Spec.SessionID,
			ResumeInterrupted: false,
		}, nil
	}
	// If execution was acknowledged, but the session ID is missing, its an inconsistent state.
	if run.Status.SessionID == nil {
		return runnerrequest.Session{}, fmt.Errorf(
			"%w: run %s acknowledged execution without a session ID",
			errRunnerProtocol, run.ID,
		)
	}
	// If execution was acknowledged, and the session ID is present, we can resume the run.
	return runnerrequest.Session{
		ID:                run.Status.SessionID,
		ResumeInterrupted: true,
	}, nil
}

// An earlier attempt's acknowledgment remains valid.
func hasAcknowledgedExecution(status models.RunStatus) bool {
	condition := models.FindStatusCondition(status.Conditions, models.RunExecutionStartedCondition)
	return condition != nil && condition.Status == models.RunConditionTrue
}

func deadlineFailure(run models.Run) models.RunFailure {
	return models.RunFailure{
		Code:    models.RunFailureDeadlineExceeded,
		Message: fmt.Sprintf("Run exceeded its deadline of %s.", run.Spec.Limits.DeadlineAt.UTC().Format(time.RFC3339)),
	}
}

func isDeadlineExceeded(run models.Run) bool {
	return !time.Now().Before(run.Spec.Limits.DeadlineAt)
}

func retryDelayBeforeDeadline(run models.Run, interval time.Duration) time.Duration {
	return min(delayUntilDeadline(run), interval)
}

func delayUntilDeadline(run models.Run) time.Duration {
	return max(time.Until(run.Spec.Limits.DeadlineAt), time.Nanosecond)
}
