package computeinstance

import (
	"context"
	"time"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
)

type ComputeInstanceOperand struct {
	ID string
}

type RunCheckpointService interface {
	GetRestoreConfig(ctx context.Context, instance *models.ComputeInstance) (*compute.RestoreConfig, error)
}

type ComputeProvider interface {
	Inspect(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
	Create(
		ctx context.Context,
		instance *models.ComputeInstance,
		restoreConfig *compute.RestoreConfig,
	) (compute.Instance, error)
	Delete(ctx context.Context, instance *models.ComputeInstance) error
}

type ComputeInstanceStatusRecorder interface {
	InternalClearRunClaim(ctx context.Context, instanceID string) error
	InternalRecordProviderInspectionFailure(ctx context.Context, instanceID string) error
	InternalRecordCheckpointRestoreFailure(ctx context.Context, instanceID string) error
	InternalRecordProviderObservation(
		ctx context.Context,
		instanceID string,
		observation compute.Instance,
	) (changed bool, err error)
	InternalMarkForDeletionIfStillIdle(
		ctx context.Context,
		instanceID string,
		observedIdleSince time.Time,
	) (bool, error)
	InternalRecordDeleting(ctx context.Context, instanceID string) error
}
