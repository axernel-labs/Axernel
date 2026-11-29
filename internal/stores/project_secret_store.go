package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ProjectSecretStore interface {
	Create(ctx context.Context, secret *models.ProjectSecret) (*models.ProjectSecret, error)
	Get(ctx context.Context, id string) (*models.ProjectSecret, error)
	GetForUpdate(ctx context.Context, id string) (*models.ProjectSecret, error)
	ListForProject(
		ctx context.Context,
		projectID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.ProjectSecret], error)
	UpdateNameAndDescription(ctx context.Context, secretID, name, description string) error
	SetCurrentVersion(ctx context.Context, secretID, versionID string) error
	Delete(ctx context.Context, secretID string) error
	IsBound(ctx context.Context, secretID string) (bool, error)
}
