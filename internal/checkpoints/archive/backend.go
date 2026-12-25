package archive

import (
	"context"
	"errors"
	"fmt"
	"io"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/checkpoints"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/storage"
	"github.com/axernel-labs/axernel/supervisor/sdk"
)

type SupervisorClient interface {
	OpenCheckpoint(ctx context.Context, instance *models.ComputeInstance, runID string) (io.ReadCloser, error)
}

type ComputeProvider interface {
	Upload(ctx context.Context, instance *models.ComputeInstance, file compute.UploadFile) error
	Execute(ctx context.Context, instance *models.ComputeInstance, command compute.Command) (compute.CommandResult, error)
}

type BackendSpec struct {
	ComputeProvider      ComputeProvider
	OrganisationResolver auth.OrganisationResolver
	Supervisor           SupervisorClient
	StorageBackend       storage.StorageBackend
}

type backend struct {
	computeProvider      ComputeProvider
	organisationResolver auth.OrganisationResolver
	supervisor           SupervisorClient
	storageBackend       storage.StorageBackend
}

func NewBackend(spec BackendSpec) checkpoints.Backend {
	return &backend{
		computeProvider:      spec.ComputeProvider,
		organisationResolver: spec.OrganisationResolver,
		supervisor:           spec.Supervisor,
		storageBackend:       spec.StorageBackend,
	}
}

func (b *backend) Capture(
	ctx context.Context,
	input checkpoints.CaptureInput,
) (*models.CheckpointData, bool, error) {
	if !sdk.ConditionTrue(input.SupervisorRun, supervisor.CHECKPOINT_READY) {
		return nil, false, nil
	}

	checkpoint := input.SupervisorRun.Status.Checkpoint
	if checkpoint == nil || checkpoint.SizeBytes < 0 {
		return nil, false, apperrors.SupervisorProtocolFailure(
			"Supervisor reported a ready checkpoint without valid archive metadata.",
		)
	}

	organisationID, err := b.organisationResolver.OrganisationID(ctx, input.Session.ProjectID)
	if err != nil {
		return nil, false, err
	}
	storageKey := models.CheckpointStorageKey(organisationID, input.Run.ID, input.Instance.ID)
	if err := b.uploadArchive(ctx, input, storageKey); err != nil {
		return nil, false, err
	}

	return &models.CheckpointData{
		Archive: &models.ArchiveCheckpoint{
			StorageKey: storageKey,
			SizeBytes:  checkpoint.SizeBytes,
		},
	}, true, nil
}

func (b *backend) uploadArchive(
	ctx context.Context,
	input checkpoints.CaptureInput,
	storageKey string,
) (operationErr error) {
	exists, err := b.storageBackend.Exists(ctx, storageKey)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	archive, err := b.supervisor.OpenCheckpoint(ctx, input.Instance, input.Run.ID)
	if err != nil {
		return err
	}
	defer func() { operationErr = errors.Join(operationErr, archive.Close()) }()

	if err := b.storageBackend.Put(ctx, storageKey, archive); err != nil && !errors.Is(err, storage.ErrAlreadyExists) {
		return fmt.Errorf("upload checkpoint for run %s: %w", input.Run.ID, err)
	}
	return nil
}

func (b *backend) Delete(ctx context.Context, checkpoint *models.RunCheckpoint) error {
	err := b.storageBackend.Delete(ctx, checkpoint.Data.Archive.StorageKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	return err
}
