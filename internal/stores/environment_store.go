package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type EnvironmentStore interface {
	Create(ctx context.Context, environment *models.Environment) (*models.Environment, error)
	UpsertPlatform(ctx context.Context, name, description string) (*models.Environment, error)
	Get(ctx context.Context, id string) (*models.Environment, error)
	GetPlatformEnvironmentByName(ctx context.Context, name string) (*models.Environment, error)
	SetCurrentVersion(ctx context.Context, environmentID, versionID string) error
}
