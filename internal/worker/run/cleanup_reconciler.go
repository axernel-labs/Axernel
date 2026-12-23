package run

import (
	"context"
	"fmt"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/worker"
)

type cleanupReconciler struct {
	instancesStore   stores.ComputeInstanceStore
	computeInstances ComputeInstanceService
	computeProvider  ComputeProvider
	statusRecorder   RunStatusRecorder
	gatewayEnabled   bool
	modelGateway     ModelGateway
	mcpAccess        MCPAccess
	runUsage         RunUsage
}

func newCleanupReconciler(spec RunWorkerSpec) *cleanupReconciler {
	return &cleanupReconciler{
		instancesStore:   spec.InstancesStore,
		computeInstances: spec.ComputeInstances,
		computeProvider:  spec.ComputeProvider,
		statusRecorder:   spec.StatusRecorder,
		gatewayEnabled:   spec.GatewayEnabled,
		modelGateway:     spec.ModelGateway,
		mcpAccess:        spec.MCPAccess,
		runUsage:         spec.RunUsage,
	}
}

func (r *cleanupReconciler) ReconcileCleanup(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (worker.Result, error) {
	if run.Status.IsCompleted() {
		return worker.Result{}, nil
	}
	instance, err := findRunComputeInstance(ctx, r.instancesStore, run, session)
	if err != nil {
		return worker.Result{}, err
	}
	if instance != nil && !canReuseComputeInstance(run, instance) {
		removed, err := r.removeComputeInstance(ctx, run.ID, instance)
		if err != nil {
			return worker.Result{}, err
		}
		if !removed {
			return worker.Result{RequeueAfter: defaultRequeueAfter}, nil
		}
	}

	if err := r.revokeRunAccess(ctx, run.ID); err != nil {
		return worker.Result{}, err
	}
	if err := r.mcpAccess.InternalDeleteRunHeaderCredentials(ctx, run.ID); err != nil {
		return worker.Result{}, err
	}
	if instance != nil {
		if err := r.computeInstances.InternalReleaseFromRun(ctx, instance.ID, run.ID); err != nil {
			return worker.Result{}, err
		}
	}

	completed, err := r.statusRecorder.InternalRecordCompleted(ctx, run)
	if err != nil {
		return worker.Result{}, err
	}
	if !completed {
		return worker.Result{Requeue: true}, nil
	}
	if err := r.requestRunUsageRecording(ctx, run.ID); err != nil {
		return worker.Result{}, err
	}
	return worker.Result{}, nil
}

func (r *cleanupReconciler) requestRunUsageRecording(ctx context.Context, runID string) error {
	if !r.gatewayEnabled {
		return nil
	}
	return r.runUsage.InternalRequestRunUsageRecording(ctx, runID)
}

func (r *cleanupReconciler) revokeRunAccess(ctx context.Context, runID string) error {
	if !r.gatewayEnabled {
		return nil
	}
	if err := r.modelGateway.InternalRevokeRunVirtualKey(ctx, runID); err != nil {
		return err
	}
	return r.mcpAccess.InternalRevokeRunAccess(ctx, runID)
}

// canReuseComputeInstance reports whether the session's next run can use this sandbox.
func canReuseComputeInstance(run *models.Run, instance *models.ComputeInstance) bool {
	switch {
	case run.Status.IsFailed():
		// The run may have left the sandbox in a bad state.
		return false
	case hasUnfinishedRestore(instance):
		// The sandbox may be missing files from the checkpoint.
		return false
	default:
		return true
	}
}

func (r *cleanupReconciler) removeComputeInstance(
	ctx context.Context,
	runID string,
	instance *models.ComputeInstance,
) (bool, error) {
	if instance.DeletionTimestamp == nil {
		if err := r.computeInstances.InternalRequestDeletion(ctx, instance.ID, runID); err != nil {
			return false, err
		}
	}
	observed, err := r.computeProvider.Inspect(ctx, instance)
	if err != nil {
		return false, fmt.Errorf("inspect compute instance %s during cleanup: %w", instance.ID, err)
	}
	return observed.State == compute.InstanceAbsent, nil
}

func findRunComputeInstance(
	ctx context.Context,
	instancesStore stores.ComputeInstanceStore,
	run *models.Run,
	session *models.Session,
) (*models.ComputeInstance, error) {
	instanceID := selectedComputeInstanceID(run, session)
	if instanceID == nil {
		return nil, nil
	}
	instance, err := instancesStore.Get(ctx, *instanceID)
	if err != nil {
		return nil, err
	}
	if run.Status.ComputeInstanceID == nil {
		if instance.ActiveRunID == nil || *instance.ActiveRunID != run.ID {
			return nil, nil
		}
	}
	if claimedByAnotherRun(instance, run.ID) {
		return nil, fmt.Errorf("compute instance %s is claimed by another run", instance.ID)
	}
	return instance, nil
}
