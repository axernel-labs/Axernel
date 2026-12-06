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
	InternalClearRunClaim(ctx context.Context, instanceID string) error
	InternalRecordProviderInspectionFailure(ctx context.Context, instanceID string) error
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
