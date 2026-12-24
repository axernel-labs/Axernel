package run

import (
	"context"
	"fmt"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/worker"
)

func (w *RunWorker) reconcileCancelledRun(ctx context.Context, run *models.Run, session *models.Session) (worker.Result, error) {
	stopped, err := w.cancelSupervisorRun(ctx, run, session)
	if err != nil {
		return worker.Result{}, err
	}
	if !stopped {
		return worker.Result{RequeueAfter: supervisorObservationInterval}, nil
	}
	return w.cleanup.ReconcileCleanup(ctx, run, session)
}

func (w *RunWorker) cancelSupervisorRun(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (bool, error) {
	instance, err := findRunComputeInstance(ctx, w.instancesStore, run, session)
	if err != nil {
		return false, err
	}
	if instance == nil {
		return true, nil
	}
	// The supervisor starts after the restore, so there is nothing to cancel yet.
	if hasUnfinishedRestore(instance) {
		return true, nil
	}
	observed, err := w.computeProvider.Inspect(ctx, instance)
	if err != nil {
		return false, fmt.Errorf("inspect compute instance %s during cancellation: %w", instance.ID, err)
	}
	switch observed.State {
	case compute.InstanceAbsent, compute.InstanceStopped:
		return true, nil
	case compute.InstanceStarting, compute.InstanceRunning:
		supervisorRun, runFound, err := w.supervisor.CancelRun(ctx, instance, run.ID)
		if err != nil {
			return false, err
		}
		if !runFound {
			return true, nil
		}
		return supervisorConditionTrue(supervisorRun, supervisor.COMPLETED), nil
	default:
		return false, fmt.Errorf("compute instance %s has unexpected state %q", instance.ID, observed.State)
	}
}
