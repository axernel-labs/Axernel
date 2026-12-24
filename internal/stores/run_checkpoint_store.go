package stores

import (
	"context"

	"github.com/axernel-labs/axernel/internal/models"
)

type RunCheckpointStore interface {
	Create(ctx context.Context, checkpoint *models.RunCheckpoint) error
	Get(ctx context.Context, runID string) (*models.RunCheckpoint, error)
	ListByRunIDs(ctx context.Context, runIDs []string) ([]models.RunCheckpoint, error)
	ListForDeletion(ctx context.Context, sessionID string, keep int32) ([]models.RunCheckpoint, error)
	Delete(ctx context.Context, runID string) error
	ListSessionIDsPendingDeletion(ctx context.Context) ([]string, error)
}
