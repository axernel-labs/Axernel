package stores

import (
	"context"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/models"
)

type ProjectUpdate struct {
	Name                     *string
	CheckpointRetentionCount *int32
}

type ProjectStore interface {
	Create(ctx context.Context, project *models.Project) error
	Get(ctx context.Context, id string) (*models.Project, error)
	List(
		ctx context.Context, organisationID string, access auth.ResourceAccess, params ListParams,
	) (*PaginatedResult[models.Project], error)
	Update(ctx context.Context, projectID string, update ProjectUpdate) (*models.Project, error)
}
