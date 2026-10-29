package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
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

	GetByRunAndName(
		ctx context.Context,
		runID string,
		name string,
	) (*models.Artifact, error)
}
