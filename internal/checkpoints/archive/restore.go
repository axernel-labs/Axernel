package archive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/axernel-labs/axernel/internal/checkpoints"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
)

const restoreArchivePath = "/tmp/axernel-checkpoint.tar.gz"

type restoreStatus struct {
	Completed bool `json:"completed"`
}

func (b *backend) GetRestorePlan(_ *models.RunCheckpoint) (*checkpoints.RestorePlan, error) {
	return &checkpoints.RestorePlan{
		StartupMode: models.ComputeInstanceStartupWait,
	}, nil
}

func (b *backend) Restore(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpoint *models.RunCheckpoint,
) error {
	restored, err := b.checkRestoreStatus(ctx, instance, checkpoint.RunID)
	if err != nil {
		return err
	}
	if restored {
		return nil
	}

	if err := b.uploadArchiveToComputeInstance(ctx, instance, checkpoint); err != nil {
		return err
	}
	return b.executeRestore(ctx, instance, checkpoint.RunID)
}

func (b *backend) uploadArchiveToComputeInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpoint *models.RunCheckpoint,
) (operationErr error) {
	archive, err := b.storageBackend.Open(ctx, checkpoint.Data.Archive.StorageKey)
	if err != nil {
		return fmt.Errorf("open checkpoint for run %s: %w", checkpoint.RunID, err)
	}
	defer func() {
		operationErr = errors.Join(operationErr, archive.Close())
	}()

	return b.computeProvider.Upload(ctx, instance, compute.UploadFile{
		DestinationPath: restoreArchivePath,
		Mode:            0600,
		Content:         archive,
	})
}

func (b *backend) executeRestore(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpointRunID string,
) error {
	result, err := b.computeProvider.Execute(ctx, instance, compute.Command{
		Args: []string{
			models.ComputeInstanceSupervisorExecutablePath, "restore",
			"--checkpoint-run-id", checkpointRunID,
			"--checkpoint", restoreArchivePath,
			"--working-directory", models.ComputeInstanceWorkspaceDirectory,
			"--session-directory", models.ComputeInstanceSessionDirectory,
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

func (b *backend) checkRestoreStatus(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpointRunID string,
) (bool, error) {
	var content bytes.Buffer
	result, err := b.computeProvider.Execute(ctx, instance, compute.Command{
		Args: []string{
			models.ComputeInstanceSupervisorExecutablePath, "restore-status",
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
