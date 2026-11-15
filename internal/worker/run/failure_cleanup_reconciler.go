package run

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
)

type failureCleanupReconciler struct {
	instancesStore   stores.ComputeInstanceStore
	computeInstances ComputeInstanceService
	computeProvider  ComputeProvider
	statusRecorder   RunStatusRecorder
	gatewayEnabled   bool
	modelGateway     ModelGateway
	mcpAccess        MCPAccess
}

func newFailureCleanupReconciler(spec RunWorkerSpec) *failureCleanupReconciler {
	return &failureCleanupReconciler{
		instancesStore:   spec.InstancesStore,
		computeInstances: spec.ComputeInstances,
		computeProvider:  spec.ComputeProvider,
		statusRecorder:   spec.StatusRecorder,
		gatewayEnabled:   spec.GatewayEnabled,
		modelGateway:     spec.ModelGateway,
		mcpAccess:        spec.MCPAccess,
	}
}

func (r *failureCleanupReconciler) ReconcileFailureCleanup(
	ctx context.Context,
	run *models.Run,
) (worker.Result, error) {
	if !meta.IsStatusConditionTrue(run.Status.Conditions, models.RunFailedCondition) {
		return worker.Result{}, nil
	}

	removed, err := r.removeComputeInstance(ctx, run)
	if err != nil {
		return worker.Result{}, err
	}
	if !removed {
		return worker.Result{RequeueAfter: defaultRequeueAfter}, nil
	}

	if r.gatewayEnabled {
		if err := r.modelGateway.InternalRevokeRunVirtualKey(ctx, run.ID); err != nil {
			return worker.Result{}, err
		}
		if err := r.mcpAccess.InternalRevokeRunAccess(ctx, run.ID); err != nil {
			return worker.Result{}, err
		}
	}

	if err := r.mcpAccess.InternalDeleteRunHeaderCredentials(ctx, run.ID); err != nil {
		return worker.Result{}, err
	}

	return worker.Result{}, r.statusRecorder.InternalRecordCompleted(ctx, run.ID)
}

func (r *failureCleanupReconciler) removeComputeInstance(
	ctx context.Context,
	run *models.Run,
) (bool, error) {
	if run.Status.ComputeInstanceID == nil {
		return true, nil
	}

	instance, err := r.instancesStore.Get(ctx, *run.Status.ComputeInstanceID)
	if err != nil {
		return false, err
	}

	if instance.DeletionTimestamp == nil {
		if err := r.computeInstances.InternalRequestDeletion(ctx, instance.ID, run.ID); err != nil {
			return false, err
		}
	}

	observed, err := r.computeProvider.Inspect(ctx, instance)
	if err != nil {
		return false, fmt.Errorf(
			"inspect compute instance %s during failure cleanup: %w",
			instance.ID,
			err,
		)
	}

	return observed.State == compute.InstanceAbsent, nil
}
