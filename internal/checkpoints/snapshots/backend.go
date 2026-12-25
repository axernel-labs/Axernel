package snapshots

import (
	"context"
	"fmt"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/checkpoints"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/supervisor/sdk"
)

type ComputeProvider interface {
	CreateSnapshot(
		ctx context.Context,
		instance *models.ComputeInstance,
	) (*compute.Snapshot, error)

	DeleteSnapshot(
		ctx context.Context,
		providerID string,
		snapshot *compute.Snapshot,
	) error
}

type SupervisorClient interface {
	GetRun(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
	) (*supervisor.Run, bool, error)
}

type BackendSpec struct {
	ComputeProvider ComputeProvider
	Supervisor      SupervisorClient
}

type backend struct {
	computeProvider ComputeProvider
	supervisor      SupervisorClient
}

func NewBackend(spec BackendSpec) checkpoints.Backend {
	return &backend{
		computeProvider: spec.ComputeProvider,
		supervisor:      spec.Supervisor,
	}
}

func (b *backend) Capture(
	ctx context.Context,
	input checkpoints.CaptureInput,
) (*models.CheckpointData, bool, error) {
	if !sdk.ConditionTrue(input.SupervisorRun, supervisor.COMPLETED) {
		return nil, false, nil
	}

	if !sdk.ConditionTrue(input.SupervisorRun, supervisor.EXECUTION_COMPLETED) ||
		sdk.ConditionTrue(input.SupervisorRun, supervisor.FAILED) ||
		sdk.ConditionTrue(input.SupervisorRun, supervisor.INTERRUPTED) {
		return nil, false, apperrors.SupervisorProtocolFailure(
			"Supervisor run did not complete successfully.",
		)
	}

	snapshot, err := b.computeProvider.CreateSnapshot(ctx, input.Instance)
	if err != nil {
		return nil, false, err
	}

	if snapshot == nil {
		return nil, false, fmt.Errorf("compute provider returned no snapshot")
	}

	switch {
	case snapshot.Modal != nil:
		return &models.CheckpointData{
			Modal: &models.ModalCheckpoint{
				ComputeProviderID: input.Instance.Spec.ProviderID,
				SnapshotID:        snapshot.Modal.SnapshotID,
			},
		}, true, nil

	default:
		return nil, false, fmt.Errorf("unsupported compute snapshot")
	}
}

func (b *backend) Delete(
	ctx context.Context,
	checkpoint *models.RunCheckpoint,
) error {
	switch {
	case checkpoint.Data.Modal != nil:
		modal := checkpoint.Data.Modal

		return b.computeProvider.DeleteSnapshot(
			ctx,
			modal.ComputeProviderID,
			&compute.Snapshot{
				Modal: &compute.ModalSnapshot{
					SnapshotID: modal.SnapshotID,
				},
			},
		)

	default:
		return fmt.Errorf("unsupported snapshot checkpoint")
	}
}
