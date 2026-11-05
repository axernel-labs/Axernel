package run

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
)

const (
	RunWorkerName                  = "runs"
	supervisorPreparationAllowance = 30 * time.Second
)

type RunWorkerSpec struct {
	ProvidersStore        stores.ComputeProviderStore
	InstancesStore        stores.ComputeInstanceStore
	ComputeInstances      ComputeInstanceClaimer
	ComputeProvider       ComputeProvider
	Allocation            ComputeAllocationReconciler
	StatusRecorder        RunStatusRecorder
	SupervisorPreparation SupervisorPreparation
	Supervisor            SupervisorClient
	Assignment            RunAssignmentReconciler
	Completion            RunCompletionReconciler
	FailureCleanup        RunFailureCleanupReconciler
}

type RunWorker struct {
	worker.BaseWorker
	providersStore        stores.ComputeProviderStore
	instancesStore        stores.ComputeInstanceStore
	computeInstances      ComputeInstanceClaimer
	computeProvider       ComputeProvider
	computeAllocation     ComputeAllocationReconciler
	statusRecorder        RunStatusRecorder
	supervisorPreparation SupervisorPreparation
	supervisor            SupervisorClient
	assignment            RunAssignmentReconciler
	completion            RunCompletionReconciler
	failureCleanup        RunFailureCleanupReconciler
}

func NewRunWorker(spec RunWorkerSpec) *RunWorker {
	return &RunWorker{
		BaseWorker:            worker.NewBaseWorker(RunWorkerName),
		providersStore:        spec.ProvidersStore,
		instancesStore:        spec.InstancesStore,
		computeInstances:      spec.ComputeInstances,
		computeProvider:       spec.ComputeProvider,
		computeAllocation:     spec.Allocation,
		statusRecorder:        spec.StatusRecorder,
		supervisorPreparation: spec.SupervisorPreparation,
		supervisor:            spec.Supervisor,
		assignment:            spec.Assignment,
		completion:            spec.Completion,
		failureCleanup:        spec.FailureCleanup,
	}
}

func (w *RunWorker) reconcileRun(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (worker.Result, error) {
	if meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCompletedCondition) {
		return worker.Result{}, nil
	}

	if ctx.Err() != nil {
		return worker.Result{}, ctx.Err()
	}

	if meta.IsStatusConditionTrue(run.Status.Conditions, models.RunFailedCondition) {
		return w.failureCleanup.ReconcileFailureCleanup(ctx, run)
	}

	result, err := w.reconcileRunExecution(ctx, run, session)
	if err == nil {
		return result, nil
	}

	if ctx.Err() != nil {
		return worker.Result{}, ctx.Err()
	}

	var terminal *apperrors.TerminalRunError
	if !errors.As(err, &terminal) {
		return worker.Result{}, err
	}

	failure := models.RunFailure{Code: terminal.Code, Message: terminal.Message}
	changed, recordErr := w.statusRecorder.InternalRecordFailure(ctx, run.ID, failure)
	if recordErr != nil {
		return worker.Result{}, recordErr
	}
	if changed {
		w.Logger().WithFields(map[string]any{
			"run_id":       run.ID,
			"failure_code": failure.Code,
			"cause":        terminal.Cause,
		}).Error(ctx, "%s", failure.Message)
	}
	return worker.Result{Requeue: true}, nil
}

func (w *RunWorker) reconcileRunExecution(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (worker.Result, error) {
	computeState, err := w.reconcileRunCompute(ctx, run, session)
	if err != nil {
		return worker.Result{}, err
	}
	if !computeState.Ready {
		return computeState.Result, nil
	}

	instance := computeState.Instance
	ready, err := w.supervisorPreparation.EnsureReady(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}
	if !ready {
		return worker.Result{}, nil
	}

	return w.reconcileSupervisorRun(ctx, run, session, instance)
}

func (w *RunWorker) reconcileSupervisorRun(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	supervisorRun, found, err := w.supervisor.GetRun(ctx, instance, run.ID)
	if err != nil {
		return worker.Result{}, err
	}
	if !found {
		return w.reconcileRunAssignment(ctx, run, session, instance)
	}

	return w.reconcileObservedSupervisorRun(ctx, run, supervisorRun)
}

func (w *RunWorker) reconcileRunAssignment(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	if !instanceHasTimeForRun(run, instance, time.Now()) {
		state, err := w.computeAllocation.ReconcileReplacement(
			ctx, run, session, instance, ComputeReplacementInsufficientLifetime,
		)
		return state.Result, err
	}

	return w.assignment.ReconcileAssignment(ctx, run, session, instance)
}

func (w *RunWorker) reconcileObservedSupervisorRun(
	ctx context.Context,
	run *models.Run,
	supervisorRun *supervisor.Run,
) (worker.Result, error) {
	if err := w.reconcileSupervisorStatus(ctx, run, supervisorRun); err != nil {
		return worker.Result{}, err
	}

	switch {
	case supervisorConditionTrue(supervisorRun, supervisor.COMPLETED):
		return w.completion.ReconcileCompletion(ctx, run, supervisorRun)
	case supervisorConditionTrue(supervisorRun, supervisor.AWAITING_CREDENTIALS):
		return w.assignment.ResupplyCredentials(ctx, run, supervisorRun)
	}

	return worker.Result{}, nil
}

func supervisorConditionTrue(run *supervisor.Run, conditionType supervisor.RunConditionType) bool {
	for _, condition := range run.Status.Conditions {
		if condition.Type == conditionType {
			return condition.Status == supervisor.TRUE &&
				condition.ObservedRunAttempt == run.Status.RunAttempt
		}
	}
	return false
}

func (w *RunWorker) reconcileSupervisorStatus(
	ctx context.Context,
	run *models.Run,
	supervisorRun *supervisor.Run,
) error {
	if supervisorConditionTrue(supervisorRun, supervisor.EXECUTION_STARTED) {
		if err := w.recordExecutionStarted(ctx, run, supervisorRun); err != nil {
			return err
		}
	}
	if supervisorConditionTrue(supervisorRun, supervisor.EXECUTION_COMPLETED) {
		return w.recordExecutionCompleted(ctx, run, supervisorRun)
	}
	return nil
}

func (w *RunWorker) recordExecutionStarted(
	ctx context.Context,
	run *models.Run,
	supervisorRun *supervisor.Run,
) error {
	if meta.IsStatusConditionTrue(run.Status.Conditions, models.RunExecutionStartedCondition) {
		return nil
	}
	if supervisorRun.Status.StartedAt == nil {
		return apperrors.SupervisorProtocolFailure(
			"Supervisor reported execution started without a start timestamp.",
		)
	}
	return w.statusRecorder.InternalRecordExecutionStarted(ctx, run.ID, *supervisorRun.Status.StartedAt)
}

func (w *RunWorker) recordExecutionCompleted(
	ctx context.Context,
	run *models.Run,
	supervisorRun *supervisor.Run,
) error {
	if meta.IsStatusConditionTrue(run.Status.Conditions, models.RunExecutionCompletedCondition) {
		return nil
	}
	if supervisorRun.Status.Submission == nil {
		return apperrors.SupervisorProtocolFailure(
			"Supervisor reported execution completed without an accepted submission.",
		)
	}
	submission, err := convertSupervisorSubmission(*supervisorRun.Status.Submission)
	if err != nil {
		return err
	}
	return w.statusRecorder.InternalRecordExecutionCompleted(ctx, run.ID, submission)
}

func convertSupervisorSubmission(submission supervisor.AcceptedSubmission) (models.RunSubmission, error) {
	switch {
	case submission.AcceptedResult != nil:
		value, err := json.Marshal(submission.AcceptedResult.Value)
		if err != nil {
			failure := apperrors.SupervisorProtocolFailure("Supervisor returned an invalid result value.")
			failure.Cause = err
			return models.RunSubmission{}, failure
		}
		return models.RunSubmission{Result: &models.RunResult{Value: value}}, nil

	case submission.NeedsInputCandidate != nil:
		questions := make([]models.RunQuestion, 0, len(submission.NeedsInputCandidate.Questions))
		for _, question := range submission.NeedsInputCandidate.Questions {
			questions = append(questions, models.RunQuestion{
				ID:     question.Id,
				Prompt: question.Prompt,
			})
		}
		return models.RunSubmission{NeedsInput: &models.RunNeedsInput{Questions: questions}}, nil

	case submission.UnableToCompleteCandidate != nil:
		return models.RunSubmission{
			UnableToComplete: &models.RunUnableToComplete{
				Reason: submission.UnableToCompleteCandidate.Reason,
			},
		}, nil
	}
	return models.RunSubmission{}, apperrors.SupervisorProtocolFailure(
		"Supervisor returned an accepted submission without an outcome.",
	)
}
