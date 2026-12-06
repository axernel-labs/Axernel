package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ProjectStore interface {
	Create(ctx context.Context, project *models.Project) error
	Get(ctx context.Context, id string) (*models.Project, error)
	List(
		ctx context.Context, organisationID string, access auth.ResourceAccess, params ListParams,
	) (*PaginatedResult[models.Project], error)
	UpdateName(ctx context.Context, project *models.Project, name string) error
}
