package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ComputeInstanceStore interface {
	MarkForDeletionIfStillIdle(
		ctx context.Context,
		instanceID string,
		observedIdleSince time.Time,
		deletionTimestamp time.Time,
	) (bool, error)
	ClaimForRun(ctx context.Context, instanceID string, runID string) (bool, error)
	ReleaseFromRun(ctx context.Context, instanceID string, runID string, idleSince time.Time) error
	ListReconcilableIDs(ctx context.Context) ([]string, error)
	Create(ctx context.Context, instance *models.ComputeInstance) (*models.ComputeInstance, error)
	Get(ctx context.Context, instanceID string) (*models.ComputeInstance, error)
	UpdateStatus(ctx context.Context, instanceID string, status models.ComputeInstanceStatus) error
}
