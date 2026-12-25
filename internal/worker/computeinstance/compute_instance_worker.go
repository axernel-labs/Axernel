package computeinstance

import (
	"context"
	"errors"
	"fmt"
	"time"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/worker"
)

const (
	ComputeInstanceWorkerName   = "compute-instances"
	PeriodicReconcileInterval   = 15 * time.Minute
	instanceObservationInterval = 1 * time.Second
	watchdogInterval            = 30 * time.Second
)

type ComputeInstanceWorkerSpec struct {
	InstancesStore       stores.ComputeInstanceStore
	Provider             ComputeProvider
	StatusRecorder       ComputeInstanceStatusRecorder
	RunCheckpointService RunCheckpointService
}

type ComputeInstanceWorker struct {
	worker.BaseWorker
	instancesStore    stores.ComputeInstanceStore
	provider          ComputeProvider
	statusRecorder    ComputeInstanceStatusRecorder
	checkpointService RunCheckpointService
}

var _ worker.Worker = (*ComputeInstanceWorker)(nil)
var _ worker.PeriodicReconcilable = (*ComputeInstanceWorker)(nil)

func NewComputeInstanceWorker(spec ComputeInstanceWorkerSpec) *ComputeInstanceWorker {
	return &ComputeInstanceWorker{
		BaseWorker:        worker.NewBaseWorker(ComputeInstanceWorkerName),
		instancesStore:    spec.InstancesStore,
		provider:          spec.Provider,
		statusRecorder:    spec.StatusRecorder,
		checkpointService: spec.RunCheckpointService,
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

	if instance.DeletionTimestamp != nil {
		return w.reconcileDeletion(ctx, instance)
	}

	if instance.Status.IsCheckpointRestoreFailed() {
		return worker.Result{}, nil
	}

	idleResult, err := w.reconcileIdleDeletionIntent(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}
	if idleResult.Requeue {
		return idleResult, nil
	}

	instanceResult, err := w.reconcileProviderInstance(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}

	return earliestRequeue(instanceResult, idleResult), nil
}

func (w *ComputeInstanceWorker) reconcileProviderInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	observed, err := w.inspectProviderInstance(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}

	switch observed.State {
	case compute.InstanceAbsent:
		if instance.Status.ProviderResourceID == "" {
			observed, err = w.provisionInstance(ctx, instance)
		}
	case compute.InstanceStarting:
		// Create is idempotent.
		observed, err = w.provisionInstance(ctx, instance)
	case compute.InstanceRunning, compute.InstanceStopped:
	default:
		return worker.Result{}, unsupportedProviderState(instance.ID, observed.State)
	}

	if errors.Is(err, compute.ErrSnapshotNotFound) {
		return worker.Result{}, w.statusRecorder.InternalRecordCheckpointRestoreFailure(
			ctx,
			instance.ID,
		)
	}

	if err != nil {
		return worker.Result{}, fmt.Errorf("provision compute instance %s: %w", instance.ID, err)
	}

	if observed.State == compute.InstanceAbsent {
		return w.reconcileAbsentInstance(ctx, instance, observed)
	}

	if err := w.recordProviderObservation(ctx, instance, observed); err != nil {
		return worker.Result{}, err
	}

	return nextProviderObservation(observed.State), nil
}

func (w *ComputeInstanceWorker) provisionInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
) (compute.Instance, error) {
	restoreConfig, err := w.checkpointService.GetRestoreConfig(ctx, instance)
	if err != nil {
		return compute.Instance{}, err
	}
	return w.provider.Create(ctx, instance, restoreConfig)
}

func (w *ComputeInstanceWorker) recordProviderObservation(
	ctx context.Context,
	instance *models.ComputeInstance,
	observed compute.Instance,
) error {
	changed, err := w.statusRecorder.InternalRecordProviderObservation(ctx, instance.ID, observed)
	if err != nil {
		return fmt.Errorf("record observation for compute instance %s: %w", instance.ID, err)
	}
	if changed {
		w.Logger().WithFields(map[string]any{
			"compute_instance_id": instance.ID,
			"session_id":          instance.Spec.SessionID,
			"provider_state":      observed.State,
		}).Info(ctx, "compute instance state updated")
	}
	return nil
}

func nextProviderObservation(state compute.InstanceState) worker.Result {
	switch state {
	case compute.InstanceStarting:
		return worker.Result{RequeueAfter: instanceObservationInterval}
	case compute.InstanceRunning:
		return worker.Result{RequeueAfter: watchdogInterval}
	default:
		return worker.Result{}
	}
}

func (w *ComputeInstanceWorker) reconcileDeletion(
	ctx context.Context,
	instance *models.ComputeInstance,
) (worker.Result, error) {
	observed, err := w.inspectProviderInstance(ctx, instance)
	if err != nil {
		return worker.Result{}, err
	}

	if observed.State == compute.InstanceAbsent {
		return w.reconcileAbsentInstance(ctx, instance, observed)
	}

	if err := w.statusRecorder.InternalRecordDeleting(ctx, instance.ID); err != nil {
		return worker.Result{}, err
	}
	if err := w.provider.Delete(ctx, instance); err != nil {
		return worker.Result{}, fmt.Errorf("delete compute instance %s: %w", instance.ID, err)
	}

	return worker.Result{RequeueAfter: instanceObservationInterval}, nil
}

func (w *ComputeInstanceWorker) reconcileAbsentInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
	observed compute.Instance,
) (worker.Result, error) {
	if err := w.statusRecorder.InternalClearRunClaim(ctx, instance.ID); err != nil {
		return worker.Result{}, fmt.Errorf(
			"clear run claim for compute instance %s: %w",
			instance.ID,
			err,
		)
	}

	return worker.Result{}, w.recordProviderObservation(ctx, instance, observed)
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

func (w *ComputeInstanceWorker) inspectProviderInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
) (compute.Instance, error) {
	observed, err := w.provider.Inspect(ctx, instance)
	if err == nil {
		return observed, nil
	}

	inspectionErr := fmt.Errorf("inspect compute instance %s: %w", instance.ID, err)
	w.Logger().WithFields(map[string]any{
		"compute_instance_id": instance.ID,
		"session_id":          instance.Spec.SessionID,
	}).Warn(ctx, "provider inspection failed: %v", err)

	statusErr := w.statusRecorder.InternalRecordProviderInspectionFailure(ctx, instance.ID)
	if statusErr != nil {
		statusErr = fmt.Errorf(
			"record inspection failure for compute instance %s: %w",
			instance.ID,
			statusErr,
		)
	}

	return compute.Instance{}, errors.Join(inspectionErr, statusErr)
}
