package run

import (
	"context"
	"fmt"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
)

const (
	supervisorLockPath      = "/axernel/state/supervisor/serve.lock"
	supervisorLogPath       = "/axernel/state/supervisor/serve.log"
	supervisorDatabasePath  = "/axernel/state/supervisor/supervisor.sqlite"
	artifactDirectory       = "/workspace/artifacts"
	supervisorListenAddress = "0.0.0.0:8080"
	supervisorRunnerAddress = "127.0.0.1:8081"
	supervisorRunnerURL     = "http://" + supervisorRunnerAddress
)

const startSupervisorScript = `log_path=$1
lock_path=$2
shift 2
nohup flock --nonblock --no-fork "$lock_path" "$@" </dev/null >>"$log_path" 2>&1 &`

type supervisorPreparationReconciler struct {
	instancesStore    stores.ComputeInstanceStore
	supervisor        SupervisorClient
	computeProvider   SupervisorComputeProvider
	checkpointService RunCheckpointService
}

func newSupervisorPreparationReconciler(spec RunWorkerSpec) *supervisorPreparationReconciler {
	return &supervisorPreparationReconciler{
		instancesStore:    spec.InstancesStore,
		computeProvider:   spec.ComputeProvider,
		checkpointService: spec.RunCheckpointService,
		supervisor:        spec.Supervisor,
	}
}

func (r *supervisorPreparationReconciler) Name() string {
	return "supervisor-preparation"
}

func (r *supervisorPreparationReconciler) Reconcile(
	ctx context.Context,
	run *models.Run,
	_ *models.Session,
) (subReconcilerResult, error) {
	instance, err := r.instancesStore.Get(ctx, *run.Status.ComputeInstanceID)
	if err != nil {
		return subReconcilerResult{}, err
	}

	switch instance.Spec.StartupMode {
	case models.ComputeInstanceStartupDefault:
		return r.reconcileDefaultStartup(ctx, instance)
	case models.ComputeInstanceStartupWait:
		return r.reconcileWaitStartup(ctx, instance)
	default:
		return subReconcilerResult{}, fmt.Errorf("unsupported compute startup mode %q", instance.Spec.StartupMode)
	}
}

func (r *supervisorPreparationReconciler) reconcileDefaultStartup(
	ctx context.Context,
	instance *models.ComputeInstance,
) (subReconcilerResult, error) {
	if err := r.supervisor.CheckReady(ctx, instance); err != nil {
		return subReconcilerResult{}, err
	}
	return r.reconcileCheckpointRestore(ctx, instance)
}

func (r *supervisorPreparationReconciler) reconcileWaitStartup(
	ctx context.Context,
	instance *models.ComputeInstance,
) (subReconcilerResult, error) {
	result, err := r.reconcileCheckpointRestore(ctx, instance)
	if err != nil || result.stopsChain() {
		return result, err
	}

	if err := r.supervisor.CheckReady(ctx, instance); err == nil {
		return subReconcilerResult{}, nil
	}
	if err := r.ensureSupervisorStarted(ctx, instance); err != nil {
		return subReconcilerResult{}, err
	}
	return subReconcilerResult{}, r.supervisor.CheckReady(ctx, instance)
}

func (r *supervisorPreparationReconciler) ensureSupervisorStarted(
	ctx context.Context,
	instance *models.ComputeInstance,
) error {
	result, err := r.computeProvider.Execute(ctx, instance, supervisorStartCommand())
	if err != nil {
		return fmt.Errorf("start supervisor on compute instance %s: %w", instance.ID, err)
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("start supervisor on compute instance %s exited with code %d", instance.ID, result.ExitCode)
	}
	return nil
}

func supervisorStartCommand() compute.Command {
	return compute.Command{
		Args: []string{
			"sh", "-c", startSupervisorScript, "start-supervisor",
			supervisorLogPath, supervisorLockPath,
			models.ComputeInstanceSupervisorExecutablePath, "serve",
			"--listen-address", supervisorListenAddress,
			"--runner-listen-address", supervisorRunnerAddress,
			"--supervisor-url", supervisorRunnerURL,
			"--database-path", supervisorDatabasePath,
			"--working-directory", models.ComputeInstanceWorkspaceDirectory,
			"--session-directory", models.ComputeInstanceSessionDirectory,
			"--artifact-directory", artifactDirectory,
		},
	}
}

func (r *supervisorPreparationReconciler) reconcileCheckpointRestore(
	ctx context.Context,
	instance *models.ComputeInstance,
) (subReconcilerResult, error) {
	if !hasUnfinishedRestore(instance) {
		return subReconcilerResult{}, nil
	}

	if err := r.checkpointService.Restore(ctx, instance); err != nil {
		return subReconcilerResult{}, err
	}

	// Reload the session before assigning the run.
	return subReconcilerResult{Requeue: true}, nil
}

func hasUnfinishedRestore(instance *models.ComputeInstance) bool {
	restore := instance.Spec.CheckpointRestore
	return restore != nil && !instance.Status.IsCheckpointRestored(restore.CheckpointRunID)
}
