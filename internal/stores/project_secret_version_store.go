package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ProjectSecretVersionStore interface {
	Create(ctx context.Context, version *models.ProjectSecretVersion) (*models.ProjectSecretVersion, error)
	Get(ctx context.Context, id string) (*models.ProjectSecretVersion, error)
	GetByVersion(ctx context.Context, secretID string, versionNumber int) (*models.ProjectSecretVersion, error)
	ListForSecret(
		ctx context.Context,
		secretID string,
		params ListParams,
	) (*PaginatedResult[models.ProjectSecretVersion], error)
}
