package run

import (
	"context"
	"encoding/json"
	"time"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"k8s.io/apimachinery/pkg/api/meta"
)

const supervisorObservationInterval = time.Second

type supervisorExecutionReconciler struct {
	sessions       SessionStatusRecorder
	instancesStore stores.ComputeInstanceStore
	supervisor     SupervisorClient
	statusRecorder RunStatusRecorder
	compute        *computeReconciler
	assigner       SupervisorRunAssigner
}

func newSupervisorExecutionReconciler(
	spec RunWorkerSpec,
	compute *computeReconciler,
) *supervisorExecutionReconciler {
	return &supervisorExecutionReconciler{
		sessions:       spec.SessionStatusRecorder,
		instancesStore: spec.InstancesStore,
		supervisor:     spec.Supervisor,
		statusRecorder: spec.StatusRecorder,
		compute:        compute,
		assigner:       spec.Assigner,
	}
}

func (r *supervisorExecutionReconciler) Name() string {
	return "supervisor-execution"
}

func (r *supervisorExecutionReconciler) Reconcile(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	instance, err := r.instancesStore.Get(ctx, *run.Status.ComputeInstanceID)
	if err != nil {
		return subReconcilerResult{}, err
	}
	supervisorRun, found, err := r.supervisor.GetRun(ctx, instance, run.ID)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !found {
		return r.reconcileAssignment(ctx, run, session, instance)
	}
	if err := r.recordObservedExecution(ctx, run, supervisorRun); err != nil {
		return subReconcilerResult{}, err
	}
	return r.reconcileObservedExecution(ctx, run, instance, supervisorRun)
}

func (r *supervisorExecutionReconciler) reconcileAssignment(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
) (subReconcilerResult, error) {
	if !instanceHasTimeForRun(run, instance, time.Now()) {
		return r.compute.reconcileComputeReplacement(
			ctx, run, session, instance, ComputeReplacementInsufficientLifetime,
		)
	}
	if err := r.assigner.Assign(ctx, run, session, instance); err != nil {
		return subReconcilerResult{}, err
	}
	return subReconcilerResult{RequeueAfter: supervisorObservationInterval}, nil
}

func (r *supervisorExecutionReconciler) reconcileObservedExecution(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
	supervisorRun *supervisor.Run,
) (subReconcilerResult, error) {
	switch {
	case supervisorConditionTrue(supervisorRun, supervisor.COMPLETED):
		return subReconcilerResult{}, nil
	case supervisorConditionTrue(supervisorRun, supervisor.AWAITING_CREDENTIALS):
		if err := r.assigner.ResupplyCredentials(ctx, run, instance, supervisorRun); err != nil {
			return subReconcilerResult{}, err
		}
		return subReconcilerResult{RequeueAfter: supervisorObservationInterval}, nil
	default:
		return subReconcilerResult{RequeueAfter: supervisorObservationInterval}, nil
	}
}

func supervisorConditionTrue(run *supervisor.Run, conditionType supervisor.RunConditionType) bool {
	condition := supervisorCondition(run, conditionType)
	return condition != nil &&
		condition.Status == supervisor.TRUE &&
		condition.ObservedRunAttempt == run.Status.RunAttempt
}

func supervisorCondition(run *supervisor.Run, conditionType supervisor.RunConditionType) *supervisor.RunCondition {
	for i := range run.Status.Conditions {
		if run.Status.Conditions[i].Type == conditionType {
			return &run.Status.Conditions[i]
		}
	}
	return nil
}

func (r *supervisorExecutionReconciler) recordObservedExecution(
	ctx context.Context,
	run *models.Run,
	supervisorRun *supervisor.Run,
) error {
	if sessionID := supervisorRun.Status.SessionId; sessionID != nil && *sessionID != "" {
		if err := r.sessions.InternalRecordRunnerSessionID(ctx, run.SessionID, *sessionID); err != nil {
			return err
		}
	}

	switch {
	case supervisorConditionTrue(supervisorRun, supervisor.FAILED):
		return supervisorExecutionFailure(supervisorRun)
	case supervisorConditionTrue(supervisorRun, supervisor.INTERRUPTED):
		return apperrors.SupervisorExecutionInterrupted()
	case supervisorConditionTrue(supervisorRun, supervisor.COMPLETED):
		if !supervisorConditionTrue(supervisorRun, supervisor.EXECUTION_COMPLETED) {
			return apperrors.SupervisorProtocolFailure(
				"Supervisor completed without a verified execution outcome.",
			)
		}
	}

	if supervisorConditionTrue(supervisorRun, supervisor.EXECUTION_STARTED) {
		if err := r.recordExecutionStarted(ctx, run, supervisorRun); err != nil {
			return err
		}
	}
	if supervisorConditionTrue(supervisorRun, supervisor.EXECUTION_COMPLETED) {
		executionCompleted := supervisorCondition(supervisorRun, supervisor.EXECUTION_COMPLETED)
		return r.recordExecutionCompleted(ctx, run, supervisorRun, executionCompleted.LastTransitionTime)
	}
	return nil
}

func supervisorExecutionFailure(run *supervisor.Run) error {
	failure := run.Status.Failure
	if failure == nil || failure.Code == "" || failure.Message == "" {
		return apperrors.SupervisorProtocolFailure(
			"Supervisor reported failure without failure details.",
		)
	}
	return apperrors.SupervisorExecutionFailed(failure.Code, failure.Message)
}

func (r *supervisorExecutionReconciler) recordExecutionStarted(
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
	return r.statusRecorder.InternalRecordExecutionStarted(ctx, run.ID, *supervisorRun.Status.StartedAt)
}

func (r *supervisorExecutionReconciler) recordExecutionCompleted(
	ctx context.Context,
	run *models.Run,
	supervisorRun *supervisor.Run,
	executionCompletedAt time.Time,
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
	return r.statusRecorder.InternalRecordExecutionCompleted(ctx, run.ID, submission, executionCompletedAt)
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
