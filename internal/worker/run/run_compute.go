package run

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (w *RunWorker) reconcileRunCompute(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (RunComputeState, error) {
	instanceID := selectedComputeInstanceID(run, session)
	if instanceID == nil {
		return w.reconcileComputeAllocation(ctx, run, session)
	}

	instance, err := w.instancesStore.Get(ctx, *instanceID)
	if apperrors.IsNotFound(err) {
		return w.computeAllocation.ReconcileMissingInstance(ctx, run, session, *instanceID)
	}
	if err != nil {
		return RunComputeState{}, err
	}

	if claimedByAnotherRun(instance, run.ID) {
		w.Logger().WithFields(map[string]any{
			"run_id":              run.ID,
			"session_id":          session.ID,
			"compute_instance_id": instance.ID,
			"owning_run_id":       *instance.ActiveRunID,
		}).Warn(ctx, "compute instance is claimed by another run")
		return RunComputeState{}, nil
	}

	if instance.DeletionTimestamp != nil {
		return w.computeAllocation.ReconcileReplacement(
			ctx, run, session, instance, ComputeReplacementDeleting,
		)
	}

	if instance.ActiveRunID == nil {
		if err := w.computeInstances.InternalClaimForRun(ctx, instance.ID, run.ID); err != nil {
			if apperrors.IsCode(err, apperrors.CodeComputeInstanceUnavailable) {
				w.Logger().WithFields(map[string]any{
					"run_id": run.ID, "session_id": session.ID, "compute_instance_id": instance.ID,
				}).Debug(ctx, "compute claim changed; reloading")
				return RunComputeState{Result: worker.Result{Requeue: true}}, nil
			}
			return RunComputeState{}, err
		}
	}

	if err := w.recordSelectedComputeInstance(ctx, run, instance.ID); err != nil {
		return RunComputeState{}, err
	}

	observed, err := w.computeProvider.Inspect(ctx, instance)
	if err != nil {
		return RunComputeState{}, fmt.Errorf(
			"inspect compute instance %s for run %s: %w", instance.ID, run.ID, err,
		)
	}

	return w.reconcileObservedRunCompute(ctx, run, session, instance, observed)
}

func (w *RunWorker) reconcileComputeAllocation(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (RunComputeState, error) {
	provider, err := w.providersStore.Get(ctx, session.ComputeProviderID)
	if err != nil {
		return RunComputeState{}, err
	}

	if !runFitsProviderLifetime(run, provider) {
		return RunComputeState{}, apperrors.ProviderLifetimeExceeded(
			run.Spec.TimeoutMinutes,
			supervisorPreparationAllowance,
			*provider.MaxLifetimeMinutes,
		)
	}

	return w.computeAllocation.ReconcileAllocation(ctx, run, session)
}

func (w *RunWorker) recordSelectedComputeInstance(
	ctx context.Context,
	run *models.Run,
	instanceID string,
) error {
	if run.Status.ComputeInstanceID != nil && *run.Status.ComputeInstanceID == instanceID {
		return nil
	}
	return w.statusRecorder.InternalRecordComputeInstance(ctx, run.ID, instanceID)
}

func (w *RunWorker) reconcileObservedRunCompute(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
	observed compute.Instance,
) (RunComputeState, error) {
	switch observed.State {
	case compute.InstanceAbsent:
		if instance.Status.ProviderResourceID != "" {
			return w.computeAllocation.ReconcileReplacement(
				ctx, run, session, instance, ComputeReplacementLost,
			)
		}
		return RunComputeState{}, w.recordWaitingForComputeCreation(ctx, run, instance)
	case compute.InstanceStopped:
		return w.computeAllocation.ReconcileReplacement(
			ctx, run, session, instance, ComputeReplacementStopped,
		)
	case compute.InstanceStarting:
		return RunComputeState{}, w.recordWaitingForComputeReadiness(ctx, run, instance)
	case compute.InstanceRunning:
		if err := w.recordComputeReady(ctx, run, instance); err != nil {
			return RunComputeState{}, err
		}
		return RunComputeState{Ready: true, Instance: instance}, nil
	default:
		return RunComputeState{}, fmt.Errorf(
			"unsupported provider state %q for compute instance %s", observed.State, instance.ID,
		)
	}
}

func (w *RunWorker) recordWaitingForComputeCreation(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) error {
	return w.recordComputeCondition(ctx, run, instance, metav1.Condition{
		Type:    models.RunComputeReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.RunComputeReasonInstanceCreating,
		Message: "Waiting for the provider to create the compute instance.",
	})
}

func (w *RunWorker) recordWaitingForComputeReadiness(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) error {
	return w.recordComputeCondition(ctx, run, instance, metav1.Condition{
		Type:    models.RunComputeReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.RunComputeReasonInstanceStarting,
		Message: "Waiting for the compute instance to start.",
	})
}

func (w *RunWorker) recordComputeReady(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) error {
	return w.recordComputeCondition(ctx, run, instance, metav1.Condition{
		Type:    models.RunComputeReadyCondition,
		Status:  metav1.ConditionTrue,
		Reason:  models.RunComputeReasonInstanceRunning,
		Message: "The provider reports the claimed compute instance is running.",
	})
}

func (w *RunWorker) recordComputeCondition(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
	condition metav1.Condition,
) error {
	changed, err := w.statusRecorder.InternalRecordComputeCondition(ctx, run.ID, condition)
	if err != nil {
		return err
	}
	if changed {
		w.Logger().WithFields(map[string]any{
			"run_id": run.ID, "session_id": run.SessionID, "compute_instance_id": instance.ID,
			"condition": condition.Type, "status": condition.Status, "reason": condition.Reason,
		}).Info(ctx, "%s", condition.Message)
	}
	return nil
}

func requiredRunWindow(run *models.Run) time.Duration {
	return time.Duration(run.Spec.TimeoutMinutes)*time.Minute + supervisorPreparationAllowance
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
