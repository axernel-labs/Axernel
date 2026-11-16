package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type FileStore interface {
	Create(ctx context.Context, file *models.File) (*models.File, error)

	Get(ctx context.Context, fileID string) (*models.File, error)

	List(
		ctx context.Context,
		orgID string,
		projectID *string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.File], error)
}
