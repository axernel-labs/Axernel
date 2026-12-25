package snapshots

import (
	"context"
	"fmt"

	"github.com/axernel-labs/axernel/internal/checkpoints"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
)

func (b *backend) GetRestorePlan(
	checkpoint *models.RunCheckpoint,
) (*checkpoints.RestorePlan, error) {
	switch {
	case checkpoint.Data.Modal != nil:
		return &checkpoints.RestorePlan{
			StartupMode: models.ComputeInstanceStartupDefault,
			RestoreConfig: &compute.RestoreConfig{
				Modal: &compute.ModalRestoreConfig{
					SnapshotID: checkpoint.Data.Modal.SnapshotID,
				},
			},
		}, nil

	default:
		return nil, fmt.Errorf("unsupported snapshot checkpoint")
	}
}

func (b *backend) Restore(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpoint *models.RunCheckpoint,
) error {
	switch {
	case checkpoint.Data.Modal != nil:
		return b.verifyModalRestore(ctx, instance, checkpoint)

	default:
		return fmt.Errorf("unsupported snapshot checkpoint")
	}
}

func (b *backend) verifyModalRestore(
	ctx context.Context,
	instance *models.ComputeInstance,
	checkpoint *models.RunCheckpoint,
) error {
	run, found, err := b.supervisor.GetRun(
		ctx,
		instance,
		checkpoint.RunID,
	)
	if err != nil {
		return err
	}

	if !found ||
		run.RunId != checkpoint.RunID ||
		run.Status.GetSessionId() != checkpoint.RunnerSessionID {
		return apperrors.SessionStateUnavailable(checkpoint.SessionID)
	}

	return nil
}
