package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ComputeInstanceStore interface {
	MarkForDeletionIfUnclaimed(ctx context.Context, instanceID string, requestedAt time.Time) (bool, error)
	MarkForDeletionIfUnclaimedOrOwnedByRun(
		ctx context.Context,
		instanceID string,
		runID string,
		requestedAt time.Time,
	) (bool, error)
	MarkForDeletionIfStillIdle(
		ctx context.Context,
		instanceID string,
		observedIdleSince time.Time,
		deletionTimestamp time.Time,
	) (bool, error)
	ClaimForRun(ctx context.Context, instanceID string, runID string) (bool, error)
	ReleaseFromRun(ctx context.Context, instanceID string, runID string, idleSince time.Time) (bool, error)
	HasLiveForProvider(ctx context.Context, providerID string) (bool, error)
	ListReconcilableIDs(ctx context.Context) ([]string, error)
	Create(ctx context.Context, instance *models.ComputeInstance) (*models.ComputeInstance, error)
	Get(ctx context.Context, instanceID string) (*models.ComputeInstance, error)
	GetForUpdate(ctx context.Context, instanceID string) (*models.ComputeInstance, error)
	ClearRunClaim(ctx context.Context, instanceID string) (bool, error)
	UpdateStatus(ctx context.Context, instanceID string, status models.ComputeInstanceStatus) error
}
