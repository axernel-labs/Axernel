package computeinstance

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

const (
	ComputeInstanceWorkerName   = "compute-instances"
	PeriodicReconcileInterval   = 15 * time.Minute
	instanceObservationInterval = 2 * time.Second
	watchdogInterval            = 30 * time.Second
)

type ComputeInstanceWorkerSpec struct {
	InstancesStore stores.ComputeInstanceStore
	Provider       ComputeProvider
	StatusRecorder ComputeInstanceStatusRecorder
}

type ComputeInstanceWorker struct {
	worker.BaseWorker
	instancesStore stores.ComputeInstanceStore
	provider       ComputeProvider
	statusRecorder ComputeInstanceStatusRecorder
}

var _ worker.Worker = (*ComputeInstanceWorker)(nil)
var _ worker.PeriodicReconcilable = (*ComputeInstanceWorker)(nil)

func NewComputeInstanceWorker(spec ComputeInstanceWorkerSpec) *ComputeInstanceWorker {
	return &ComputeInstanceWorker{
		BaseWorker:     worker.NewBaseWorker(ComputeInstanceWorkerName),
		instancesStore: spec.InstancesStore,
		provider:       spec.Provider,
		statusRecorder: spec.StatusRecorder,
	}
}

func (w *ComputeInstanceWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *ComputeInstanceWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	instanceIDs, err := w.instancesStore.ListReconcilableIDs(ctx)
	if err != nil {
		return nil, err
	}

	w.Logger().WithField("instance_count", len(instanceIDs)).Debug(ctx, "discovered compute instances")

	operands := make([]worker.Operand, 0, len(instanceIDs))
	for _, instanceID := range instanceIDs {
		operands = append(operands, ComputeInstanceOperand{ID: instanceID})
	}
	return operands, nil
}

func (w *ComputeInstanceWorker) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	instanceID := operand.(ComputeInstanceOperand).ID

	instance, err := w.instancesStore.Get(ctx, instanceID)
	if apperrors.IsNotFound(err) {
		w.Logger().WithField("instance_id", instanceID).Debug(ctx, "compute instance no longer exists")
		return worker.Result{}, nil
	}
	if err != nil {
		return worker.Result{}, fmt.Errorf("load compute instance %s: %w", instanceID, err)
	}

	idleResult, err := w.reconcileIdleDeletionIntent(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}
	if idleResult.Requeue {
		return idleResult, nil
	}

	instanceResult, err := w.reconcileInstance(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}

	return earliestRequeue(instanceResult, idleResult), nil
}

func (w *ComputeInstanceWorker) reconcileInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	providerInstance, err := w.provider.Inspect(ctx, instance)
	if err != nil {
		return worker.Result{}, fmt.Errorf("inspect compute instance %s: %w", instance.ID, err)
	}

	w.Logger().WithFields(map[string]any{
		"instance_id":          instance.ID,
		"provider_resource_id": providerInstance.ProviderResourceID,
		"provider_state":       providerInstance.State,
	}).Debug(ctx, "observed compute instance")

	if instance.DeletionTimestamp != nil {
		return w.reconcileDeletion(ctx, instance, providerInstance)
	}

	switch providerInstance.State {
	case compute.InstanceAbsent:
		return w.reconcileAbsentInstance(ctx, instance)
	case compute.InstanceStarting:
		return w.reconcileInstanceCreation(ctx, instance)
	case compute.InstanceRunning:
		return w.reconcileRunningInstance(ctx, instance, providerInstance)
	case compute.InstanceStopped:
		return w.reconcileStoppedInstance(ctx, instance, providerInstance)
	default:
		return worker.Result{}, unsupportedProviderState(instance.ID, providerInstance.State)
	}
}

func (w *ComputeInstanceWorker) reconcileRunningInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
	providerInstance compute.Instance,
) (worker.Result, error) {
	if instance.Status.ProviderResourceID != providerInstance.ProviderResourceID {
		return worker.Result{Requeue: true}, w.statusRecorder.InternalRecordProviderResourceID(
			ctx,
			instance.ID,
			providerInstance.ProviderResourceID,
		)
	}
	return worker.Result{RequeueAfter: watchdogInterval}, w.recordObservedState(ctx, instance.ID, providerInstance.State)
}

func (w *ComputeInstanceWorker) reconcileStoppedInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
	providerInstance compute.Instance,
) (worker.Result, error) {
	if err := w.recordProviderResourceID(ctx, instance, providerInstance.ProviderResourceID); err != nil {
		return worker.Result{}, err
	}
	return worker.Result{}, w.statusRecorder.InternalRecordStopped(ctx, instance.ID)
}

func (w *ComputeInstanceWorker) reconcileAbsentInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	if instance.Status.ProviderResourceID != "" {
		return worker.Result{}, w.statusRecorder.InternalRecordGone(ctx, instance.ID)
	}

	return w.reconcileInstanceCreation(ctx, instance)
}

func (w *ComputeInstanceWorker) reconcileInstanceCreation(
	ctx context.Context,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	providerInstance, err := w.provider.Create(ctx, instance)
	if err != nil {
		return worker.Result{}, fmt.Errorf("create compute instance %s: %w", instance.ID, err)
	}

	if err := w.recordProviderResourceID(ctx, instance, providerInstance.ProviderResourceID); err != nil {
		return worker.Result{}, err
	}
	if err := w.recordObservedState(ctx, instance.ID, providerInstance.State); err != nil {
		return worker.Result{}, err
	}

	if providerInstance.State == compute.InstanceStarting {
		return worker.Result{RequeueAfter: instanceObservationInterval}, nil
	}
	if providerInstance.State == compute.InstanceRunning {
		return worker.Result{RequeueAfter: watchdogInterval}, nil
	}
	return worker.Result{}, nil
}

func (w *ComputeInstanceWorker) reconcileDeletion(
	ctx context.Context,
	instance *models.ComputeInstance,
	providerInstance compute.Instance,
) (worker.Result, error) {
	if providerInstance.State == compute.InstanceAbsent {
		return worker.Result{}, w.statusRecorder.InternalRecordGone(ctx, instance.ID)
	}

	if err := w.statusRecorder.InternalRecordDeleting(ctx, instance.ID); err != nil {
		return worker.Result{}, err
	}
	if err := w.provider.Delete(ctx, instance); err != nil {
		return worker.Result{}, fmt.Errorf("delete compute instance %s: %w", instance.ID, err)
	}

	return worker.Result{RequeueAfter: instanceObservationInterval}, nil
}

func (w *ComputeInstanceWorker) recordProviderResourceID(
	ctx context.Context,
	instance *models.ComputeInstance,
	providerResourceID string,
) error {
	if providerResourceID == "" || providerResourceID == instance.Status.ProviderResourceID {
		return nil
	}

	if err := w.statusRecorder.InternalRecordProviderResourceID(ctx, instance.ID, providerResourceID); err != nil {
		return fmt.Errorf("record provider resource ID for compute instance %s: %w", instance.ID, err)
	}
	instance.Status.ProviderResourceID = providerResourceID
	return nil
}

func (w *ComputeInstanceWorker) recordObservedState(
	ctx context.Context,
	instanceID string,
	state compute.InstanceState,
) error {
	switch state {
	case compute.InstanceAbsent:
		return w.statusRecorder.InternalRecordGone(ctx, instanceID)
	case compute.InstanceStarting:
		return w.statusRecorder.InternalRecordStarting(ctx, instanceID)
	case compute.InstanceRunning:
		return w.statusRecorder.InternalRecordReady(ctx, instanceID)
	case compute.InstanceStopped:
		return w.statusRecorder.InternalRecordStopped(ctx, instanceID)
	default:
		return unsupportedProviderState(instanceID, state)
	}
}

func unsupportedProviderState(instanceID string, state compute.InstanceState) error {
	return fmt.Errorf("compute instance %s has unsupported provider state %q", instanceID, state)
}

func (w *ComputeInstanceWorker) reconcileIdleDeletionIntent(
	ctx context.Context,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	if instance.DeletionTimestamp != nil {
		return worker.Result{}, nil
	}
	if instance.ActiveRunID != nil {
		return worker.Result{}, nil
	}
	if instance.Status.IdleSince == nil {
		return worker.Result{}, nil
	}

	timeoutMinutes := instance.Spec.IdleTimeoutMinutes
	if timeoutMinutes == nil || *timeoutMinutes == 0 {
		return worker.Result{}, nil
	}

	idleDeadline := instance.Status.IdleSince.Add(
		time.Duration(*timeoutMinutes) * time.Minute,
	)

	if remaining := time.Until(idleDeadline); remaining > 0 {
		return worker.Result{RequeueAfter: remaining}, nil
	}

	_, err := w.statusRecorder.InternalMarkForDeletionIfStillIdle(
		ctx,
		instance.ID,
		*instance.Status.IdleSince,
	)
	if err != nil {
		return worker.Result{}, fmt.Errorf(
			"mark idle compute instance %s for deletion: %w",
			instance.ID,
			err,
		)
	}

	return worker.Result{Requeue: true}, nil
}

func earliestRequeue(left, right worker.Result) worker.Result {
	switch {
	case left.Requeue || right.Requeue:
		return worker.Result{Requeue: true}
	case left.RequeueAfter == 0:
		return right
	case right.RequeueAfter == 0:
		return left
	case left.RequeueAfter < right.RequeueAfter:
		return left
	default:
		return right
	}
}
