package computeinstance

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
)

type ComputeInstanceOperand struct {
	ID string
}

type ComputeProvider interface {
	Inspect(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
	Create(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
	Delete(ctx context.Context, instance *models.ComputeInstance) error
}

type ComputeInstanceStatusRecorder interface {
	InternalMarkForDeletionIfStillIdle(
		ctx context.Context,
		instanceID string,
		observedIdleSince time.Time,
	) (bool, error)
	InternalRecordProviderResourceID(ctx context.Context, instanceID string, providerResourceID string) error
	InternalRecordStarting(ctx context.Context, instanceID string) error
	InternalRecordReady(ctx context.Context, instanceID string) error
	InternalRecordStopped(ctx context.Context, instanceID string) error
	InternalRecordDeleting(ctx context.Context, instanceID string) error
	InternalRecordGone(ctx context.Context, instanceID string) error
}
