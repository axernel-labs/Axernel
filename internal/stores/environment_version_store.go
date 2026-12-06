package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type EnvironmentVersionStore interface {
	Create(ctx context.Context, version *models.EnvironmentVersion) (*models.EnvironmentVersion, error)
	Get(ctx context.Context, id string) (*models.EnvironmentVersion, error)
	GetAvailableForProject(ctx context.Context, projectID, versionID string) (*models.EnvironmentVersion, error)
	ListForEnvironment(
		ctx context.Context,
		environmentID string,
		params ListParams,
	) (*PaginatedResult[models.EnvironmentVersion], error)
}
