package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/storage"
)

const (
	restoreArchivePath       = "/tmp/axernel-checkpoint.tar.gz"
	supervisorExecutablePath = "/axernel/bin/supervisor"
	workspaceDirectory       = "/workspace"
	sessionDirectory         = "/axernel/state/sessions"
	supervisorLockPath       = "/axernel/state/supervisor/serve.lock"
	supervisorLogPath        = "/axernel/state/supervisor/serve.log"
	supervisorDatabasePath   = "/axernel/state/supervisor/supervisor.sqlite"
	artifactDirectory        = "/workspace/artifacts"
	supervisorListenAddress  = "0.0.0.0:8080"
	supervisorRunnerAddress  = "127.0.0.1:8081"
	supervisorRunnerURL      = "http://" + supervisorRunnerAddress
)

const startSupervisorScript = `log_path=$1
lock_path=$2
shift 2
nohup flock --nonblock --no-fork "$lock_path" "$@" </dev/null >>"$log_path" 2>&1 &`

type restoreStatus struct {
	Completed bool `json:"completed"`
}

type supervisorPreparationReconciler struct {
	instancesStore  stores.ComputeInstanceStore
	supervisor      SupervisorClient
	checkpointStore stores.RunCheckpointStore
	storageBackend  storage.StorageBackend
	computeProvider SupervisorComputeProvider
	checkpoints     RunCheckpointService
}

func newSupervisorPreparationReconciler(spec RunWorkerSpec) *supervisorPreparationReconciler {
	return &supervisorPreparationReconciler{
		instancesStore:  spec.InstancesStore,
		checkpointStore: spec.RunCheckpointStore,
		storageBackend:  spec.StorageBackend,
		computeProvider: spec.ComputeProvider,
		checkpoints:     spec.RunCheckpointService,
		supervisor:      spec.Supervisor,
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
	result, err := r.reconcileCheckpointRestore(ctx, instance)
	if err != nil || result.stopsChain() {
		return result, err
	}

	readinessErr := r.supervisor.CheckReady(ctx, instance)
	if readinessErr == nil {
		return subReconcilerResult{}, nil
	}

	switch instance.Spec.StartupMode {
	case models.ComputeInstanceStartupDefault:
		return subReconcilerResult{}, readinessErr
	case models.ComputeInstanceStartupWait:
		if err := r.ensureSupervisorStarted(ctx, instance); err != nil {
			return subReconcilerResult{}, err
		}
	default:
		return subReconcilerResult{}, fmt.Errorf("unsupported compute startup mode %q", instance.Spec.StartupMode)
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
			supervisorExecutablePath, "serve",
			"--listen-address", supervisorListenAddress,
			"--runner-listen-address", supervisorRunnerAddress,
			"--supervisor-url", supervisorRunnerURL,
			"--database-path", supervisorDatabasePath,
			"--working-directory", workspaceDirectory,
			"--session-directory", sessionDirectory,
			"--artifact-directory", artifactDirectory,
		},
	}
}

func (r *supervisorPreparationReconciler) reconcileCheckpointRestore(
	ctx context.Context,
	instance *models.ComputeInstance,
) (subReconcilerResult, error) {
	restore := instance.Spec.CheckpointRestore
	if restore == nil {
		return subReconcilerResult{}, nil
	}

	checkpointRunID := restore.CheckpointRunID
	if instance.Status.IsCheckpointRestored(checkpointRunID) {
		return subReconcilerResult{}, nil
	}

	restoredInSandbox, err := r.checkCheckpointRestoreStatus(ctx, instance, checkpointRunID)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !restoredInSandbox {
		if err := r.uploadCheckpoint(ctx, instance, checkpointRunID); err != nil {
			return subReconcilerResult{}, err
		}
		if err := r.executeCheckpointRestore(ctx, instance, checkpointRunID); err != nil {
			return subReconcilerResult{}, err
		}
	}

	if err := r.checkpoints.InternalRecordRestoration(ctx, instance.ID, checkpointRunID); err != nil {
		return subReconcilerResult{}, err
	}

	// Reload the session before assigning the run.
	return subReconcilerResult{Requeue: true}, nil
}

func hasUnfinishedRestore(instance *models.ComputeInstance) bool {
	restore := instance.Spec.CheckpointRestore
	return restore != nil && !instance.Status.IsCheckpointRestored(restore.CheckpointRunID)
}

func (r *supervisorPreparationReconciler) uploadCheckpoint(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpointRunID string,
) (operationErr error) {
	checkpoint, err := r.checkpointStore.Get(ctx, checkpointRunID)
	if err != nil {
		return err
	}
	if checkpoint.SessionID != instance.Spec.SessionID {
		return fmt.Errorf("checkpoint run %s does not belong to session %s", checkpointRunID, instance.Spec.SessionID)
	}
	if checkpoint.DeletedAt != nil {
		return apperrors.SessionStateUnavailable(instance.Spec.SessionID)
	}

	archive, err := r.storageBackend.Open(ctx, checkpoint.StorageKey)
	if err != nil {
		return fmt.Errorf("open checkpoint for run %s: %w", checkpointRunID, err)
	}
	defer func() {
		operationErr = errors.Join(operationErr, archive.Close())
	}()

	return r.computeProvider.Upload(ctx, instance, compute.UploadFile{
		DestinationPath: restoreArchivePath,
		Mode:            0600,
		Content:         archive,
	})
}

func (r *supervisorPreparationReconciler) executeCheckpointRestore(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpointRunID string,
) error {
	result, err := r.computeProvider.Execute(ctx, instance, compute.Command{
		Args: []string{
			supervisorExecutablePath, "restore",
			"--checkpoint-run-id", checkpointRunID,
			"--checkpoint", restoreArchivePath,
			"--working-directory", workspaceDirectory,
			"--session-directory", sessionDirectory,
		},
	})
	if err != nil {
		return fmt.Errorf("restore checkpoint on compute instance %s: %w", instance.ID, err)
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("restore checkpoint on compute instance %s exited with code %d", instance.ID, result.ExitCode)
	}
	return nil
}

func (r *supervisorPreparationReconciler) checkCheckpointRestoreStatus(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpointRunID string,
) (bool, error) {
	var content bytes.Buffer
	result, err := r.computeProvider.Execute(ctx, instance, compute.Command{
		Args: []string{
			supervisorExecutablePath, "restore-status",
			"--checkpoint-run-id", checkpointRunID,
		},
		Stdout: &content,
	})
	if err != nil {
		return false, fmt.Errorf("check restore status on compute instance %s: %w", instance.ID, err)
	}
	if result.ExitCode != 0 {
		return false, fmt.Errorf(
			"check restore status on compute instance %s exited with code %d",
			instance.ID, result.ExitCode,
		)
	}
	var status restoreStatus
	if err := json.Unmarshal(content.Bytes(), &status); err != nil {
		return false, fmt.Errorf("decode checkpoint restore status: %w", err)
	}
	return status.Completed, nil
}
