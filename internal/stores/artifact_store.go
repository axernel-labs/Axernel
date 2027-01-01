package stores

import (
	"context"

	"github.com/axernel-labs/axernel/internal/models"
)

type ArtifactStore interface {
	SetStorageKey(ctx context.Context, artifactID string, storageKey string) error
	UpdateStatus(ctx context.Context, artifactID string, status models.ArtifactStatus) error

	Create(
		ctx context.Context,
		artifact *models.Artifact,
	) (*models.Artifact, error)

	Get(
		ctx context.Context,
		artifactID string,
	) (*models.Artifact, error)

	ListByRunAndIDs(ctx context.Context, runID string, artifactIDs []string) ([]models.Artifact, error)

	GetByRunAndName(
		ctx context.Context,
		runID string,
		name string,
	) (*models.Artifact, error)
}
