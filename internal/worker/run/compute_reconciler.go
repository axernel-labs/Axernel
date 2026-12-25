package run

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/logger"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Includes the first one, so a run gets two replacements.
const maxComputeInstancesPerRun = 3

type computeReconciler struct {
	runsStore         stores.RunStore
	providersStore    stores.ComputeProviderStore
	instancesStore    stores.ComputeInstanceStore
	computeInstances  ComputeInstanceService
	computeProvider   ComputeProvider
	checkpointService RunCheckpointService
	statusRecorder    RunStatusRecorder
	logger            logger.Logger
}

func newComputeReconciler(spec RunWorkerSpec, log logger.Logger) *computeReconciler {
	return &computeReconciler{
		runsStore:         spec.RunsStore,
		providersStore:    spec.ProvidersStore,
		instancesStore:    spec.InstancesStore,
		computeInstances:  spec.ComputeInstances,
		computeProvider:   spec.ComputeProvider,
		checkpointService: spec.RunCheckpointService,
		statusRecorder:    spec.StatusRecorder,
		logger:            log,
	}
}

func (r *computeReconciler) Name() string {
	return "compute-reconciler"
}

func (r *computeReconciler) Reconcile(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	instanceID := selectedComputeInstanceID(run, session)
	if instanceID == nil {
		return r.reconcileComputeAllocation(ctx, run, session)
	}

	return r.reconcileSelectedComputeInstance(ctx, run, session, *instanceID)
}

func (r *computeReconciler) reconcileSelectedComputeInstance(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instanceID string,
) (subReconcilerResult, error) {
	instance, err := r.instancesStore.Get(ctx, instanceID)
	if apperrors.IsNotFound(err) {
		return subReconcilerResult{}, apperrors.ComputeInstanceRecordMissing(instanceID)
	}
	if err != nil {
		return subReconcilerResult{}, err
	}

	if claimedByAnotherRun(instance, run.ID) {
		r.logger.WithFields(map[string]any{
			"run_id":              run.ID,
			"session_id":          session.ID,
			"compute_instance_id": instance.ID,
			"owning_run_id":       *instance.ActiveRunID,
		}).Warn(ctx, "compute instance is claimed by another run")
		return subReconcilerResult{Stop: true}, nil
	}

	if instance.DeletionTimestamp != nil {
		return r.reconcileComputeReplacement(
			ctx, run, session, instance, ComputeReplacementDeleting,
		)
	}

	observed, err := r.computeProvider.Inspect(ctx, instance)
	if err != nil {
		return subReconcilerResult{}, fmt.Errorf(
			"inspect compute instance %s for run %s: %w", instance.ID, run.ID, err,
		)
	}

	return r.reconcileObservedRunCompute(ctx, run, session, instance, observed)
}

func (r *computeReconciler) selectNewInstanceStartup(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (ComputeInstanceStartup, error) {
	// The run may be crashing its sandboxes, so don't keep replacing them.
	if run.Status.ComputeInstancesUsed >= maxComputeInstancesPerRun {
		return ComputeInstanceStartup{}, apperrors.ComputeInstanceLimitExhausted(run.ID, maxComputeInstancesPerRun)
	}

	// Pick up from the last checkpoint if there is one.
	checkpointRunID := session.Status.LatestCheckpointRunID
	if checkpointRunID != nil {
		mode, err := r.checkpointService.GetRestoreStartupMode(ctx, session.ID, *checkpointRunID)
		if err != nil {
			return ComputeInstanceStartup{}, err
		}
		return ComputeInstanceStartup{
			Mode: mode,
			CheckpointRestore: &models.CheckpointRestoreSpec{
				CheckpointRunID: *checkpointRunID,
			},
		}, nil
	}

	hasEarlierSuccessfulRun, err := r.runsStore.HasEarlierSuccessfulRun(ctx, session.ID, run.ID)
	if err != nil {
		return ComputeInstanceStartup{}, err
	}
	// Starting empty would silently forget that run's work.
	if hasEarlierSuccessfulRun {
		return ComputeInstanceStartup{}, apperrors.SessionStateUnavailable(session.ID)
	}
	// This run lost its sandbox midway. Repeating it could redo its actions or loop forever.
	if run.Status.HasExecutionStarted() {
		return ComputeInstanceStartup{}, apperrors.ComputeInstanceLost(run.ID)
	}

	// Nothing to lose, so start empty.
	return ComputeInstanceStartup{
		Mode: models.ComputeInstanceStartupDefault,
	}, nil
}

func (r *computeReconciler) reconcileComputeAllocation(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	input, err := r.buildNewInstanceInput(ctx, run, session)
	if err != nil {
		return subReconcilerResult{}, err
	}

	instance, err := r.computeInstances.CreateAndAssociateWithSession(
		ctx,
		input,
	)
	if apperrors.IsCode(err, apperrors.CodeAlreadyExists) {
		return subReconcilerResult{Requeue: true}, nil
	}
	if err != nil {
		return subReconcilerResult{}, err
	}

	if err := r.computeInstances.InternalClaimForRun(ctx, instance.ID, run.ID); err != nil {
		return subReconcilerResult{}, err
	}

	if err := r.recordSelectedComputeInstanceForRun(ctx, run, instance.ID); err != nil {
		return subReconcilerResult{}, err
	}

	return subReconcilerResult{Requeue: true}, nil
}

func (r *computeReconciler) buildNewInstanceInput(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (CreateComputeInstanceInput, error) {
	provider, err := r.providersStore.Get(ctx, session.ComputeProviderID)
	if err != nil {
		return CreateComputeInstanceInput{}, err
	}

	if !runFitsProviderLifetime(run, provider) {
		return CreateComputeInstanceInput{}, apperrors.ProviderLifetimeExceeded(
			run.Spec.TimeoutMinutes,
			SupervisorPreparationAllowance,
			*provider.MaxLifetimeMinutes,
		)
	}

	startup, err := r.selectNewInstanceStartup(ctx, run, session)
	if err != nil {
		return CreateComputeInstanceInput{}, err
	}

	return CreateComputeInstanceInput{
		SessionID:         session.ID,
		StartupMode:       startup.Mode,
		CheckpointRestore: startup.CheckpointRestore,
	}, nil
}

func (r *computeReconciler) reconcileComputeReplacement(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
	reason ComputeReplacementReason,
) (subReconcilerResult, error) {
	if err := r.recordWaitingForComputeReplacement(ctx, run, instance, reason); err != nil {
		return subReconcilerResult{}, err
	}

	removed, err := r.reconcileOldInstanceRemoval(ctx, run, instance)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !removed {
		return subReconcilerResult{Stop: true}, nil
	}

	return r.reconcileReplacementInstance(ctx, run, session, instance.ID)
}

func (r *computeReconciler) reconcileReplacementInstance(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	previousInstanceID string,
) (subReconcilerResult, error) {
	currentInstanceID := session.Status.CurrentComputeInstanceID
	if currentInstanceID == nil {
		return subReconcilerResult{}, apperrors.SessionComputeReferenceMissing(session.ID)
	}
	if *currentInstanceID == previousInstanceID {
		return r.createReplacementForRun(ctx, run, session, previousInstanceID)
	}

	return r.reconcileSelectedComputeInstance(ctx, run, session, *currentInstanceID)
}

func (r *computeReconciler) reconcileOldInstanceRemoval(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) (bool, error) {
	if instance.DeletionTimestamp == nil {
		if err := r.computeInstances.InternalRequestDeletion(ctx, instance.ID, run.ID); err != nil {
			return false, err
		}
	}

	observed, err := r.computeProvider.Inspect(ctx, instance)
	if err != nil {
		return false, err
	}
	return observed.State == compute.InstanceAbsent, nil
}

func (r *computeReconciler) createReplacementForRun(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	oldInstanceID string,
) (subReconcilerResult, error) {
	input, err := r.buildNewInstanceInput(ctx, run, session)
	if err != nil {
		return subReconcilerResult{}, err
	}

	replacement, err := r.computeInstances.CreateReplacementAndAssociateWithSession(
		ctx,
		oldInstanceID,
		input,
	)
	if apperrors.IsCode(err, apperrors.CodeSessionComputeInstanceMismatch) {
		return subReconcilerResult{Requeue: true}, nil
	}
	if err != nil {
		return subReconcilerResult{}, err
	}

	if err := r.computeInstances.InternalClaimForRun(ctx, replacement.ID, run.ID); err != nil {
		return subReconcilerResult{}, err
	}
	if err := r.recordSelectedComputeInstanceForRun(ctx, run, replacement.ID); err != nil {
		return subReconcilerResult{}, err
	}

	return subReconcilerResult{Requeue: true}, nil
}

func (r *computeReconciler) recordWaitingForComputeReplacement(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
	reason ComputeReplacementReason,
) error {
	condition := metav1.Condition{
		Type:   models.RunComputeReadyCondition,
		Status: metav1.ConditionFalse,
	}

	switch reason {
	case ComputeReplacementLost:
		condition.Reason = models.RunComputeReasonLost
		condition.Message = "The provider reports the previous compute instance is absent."
	case ComputeReplacementDeleting:
		condition.Reason = models.RunComputeReasonDeleting
		condition.Message = "Waiting for the previous compute instance to be deleted."
	case ComputeReplacementStopped:
		condition.Reason = models.RunComputeReasonStopped
		condition.Message = "The previous compute instance stopped and requires replacement."
	case ComputeReplacementInsufficientLifetime:
		condition.Reason = models.RunComputeReasonInsufficientLifetime
		condition.Message = "The compute instance has insufficient remaining lifetime for the run."
	default:
		return fmt.Errorf("unsupported compute replacement reason %q", reason)
	}

	return r.recordComputeCondition(ctx, run, instance, condition)
}

func (r *computeReconciler) recordSelectedComputeInstanceForRun(
	ctx context.Context,
	run *models.Run,
	instanceID string,
) error {
	if run.Status.ComputeInstanceID != nil && *run.Status.ComputeInstanceID == instanceID {
		return nil
	}
	if err := r.statusRecorder.InternalRecordComputeInstance(ctx, run.ID, instanceID); err != nil {
		return err
	}
	run.Status.ComputeInstanceID = &instanceID
	return nil
}

func (r *computeReconciler) reconcileObservedRunCompute(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
	observed compute.Instance,
) (subReconcilerResult, error) {
	switch {
	case observed.State == compute.InstanceStopped:
		return r.reconcileComputeReplacement(
			ctx, run, session, instance, ComputeReplacementStopped,
		)
	case observed.State == compute.InstanceAbsent && instance.Status.ProviderResourceID != "":
		return r.reconcileComputeReplacement(
			ctx, run, session, instance, ComputeReplacementLost,
		)
	}

	claimed, err := r.claimComputeInstanceForRun(ctx, run, session, instance)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !claimed {
		return subReconcilerResult{Requeue: true}, nil
	}

	if instance.Status.IsCheckpointRestoreFailed() {
		return subReconcilerResult{}, apperrors.SessionStateUnavailable(session.ID)
	}

	switch observed.State {
	case compute.InstanceAbsent:
		return subReconcilerResult{Stop: true}, r.recordWaitingForComputeCreation(ctx, run, instance)
	case compute.InstanceStarting:
		return subReconcilerResult{Stop: true}, r.recordWaitingForComputeReadiness(ctx, run, instance)
	case compute.InstanceRunning:
		return subReconcilerResult{}, r.recordComputeReady(ctx, run, instance)
	default:
		return subReconcilerResult{}, fmt.Errorf(
			"unsupported provider state %q for compute instance %s", observed.State, instance.ID,
		)
	}
}

func (r *computeReconciler) claimComputeInstanceForRun(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
) (bool, error) {
	if instance.ActiveRunID == nil {
		if err := r.computeInstances.InternalClaimForRun(ctx, instance.ID, run.ID); err != nil {
			if apperrors.IsCode(err, apperrors.CodeComputeInstanceUnavailable) {
				r.logger.WithFields(map[string]any{
					"run_id": run.ID, "session_id": session.ID, "compute_instance_id": instance.ID,
				}).Debug(ctx, "compute claim changed; reloading")
				return false, nil
			}
			return false, err
		}
	}

	if err := r.recordSelectedComputeInstanceForRun(ctx, run, instance.ID); err != nil {
		return false, err
	}
	return true, nil
}

func (r *computeReconciler) recordWaitingForComputeCreation(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) error {
	return r.recordComputeCondition(ctx, run, instance, metav1.Condition{
		Type:    models.RunComputeReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.RunComputeReasonInstanceCreating,
		Message: "Waiting for the provider to create the compute instance.",
	})
}

func (r *computeReconciler) recordWaitingForComputeReadiness(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) error {
	return r.recordComputeCondition(ctx, run, instance, metav1.Condition{
		Type:    models.RunComputeReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.RunComputeReasonInstanceStarting,
		Message: "Waiting for the compute instance to start.",
	})
}

func (r *computeReconciler) recordComputeReady(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) error {
	return r.recordComputeCondition(ctx, run, instance, metav1.Condition{
		Type:    models.RunComputeReadyCondition,
		Status:  metav1.ConditionTrue,
		Reason:  models.RunComputeReasonInstanceRunning,
		Message: "The provider reports the claimed compute instance is running.",
	})
}

func (r *computeReconciler) recordComputeCondition(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
	condition metav1.Condition,
) error {
	changed, err := r.statusRecorder.InternalRecordComputeCondition(ctx, run.ID, condition)
	if err != nil {
		return err
	}
	if changed {
		r.logger.WithFields(map[string]any{
			"run_id": run.ID, "session_id": run.SessionID, "compute_instance_id": instance.ID,
			"condition": condition.Type, "status": condition.Status, "reason": condition.Reason,
		}).Info(ctx, "%s", condition.Message)
	}
	return nil
}

func requiredRunWindow(run *models.Run) time.Duration {
	return time.Duration(run.Spec.TimeoutMinutes)*time.Minute + SupervisorPreparationAllowance
}

func runFitsProviderLifetime(run *models.Run, provider *models.ComputeProvider) bool {
	if provider.MaxLifetimeMinutes == nil {
		return true
	}
	lifetime := time.Duration(*provider.MaxLifetimeMinutes) * time.Minute
	return requiredRunWindow(run) <= lifetime
}

func instanceHasTimeForRun(run *models.Run, instance *models.ComputeInstance, now time.Time) bool {
	if instance.Spec.MaxLifetimeMinutes == nil {
		return true
	}
	lifetime := time.Duration(*instance.Spec.MaxLifetimeMinutes) * time.Minute
	expiresAt := instance.CreatedAt.Add(lifetime)
	return !now.Add(requiredRunWindow(run)).After(expiresAt)
}

func selectedComputeInstanceID(run *models.Run, session *models.Session) *string {
	if run.Status.ComputeInstanceID != nil {
		return run.Status.ComputeInstanceID
	}
	return session.Status.CurrentComputeInstanceID
}

func claimedByAnotherRun(instance *models.ComputeInstance, runID string) bool {
	return instance.ActiveRunID != nil && *instance.ActiveRunID != runID
}
