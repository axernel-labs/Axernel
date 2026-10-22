package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ModelProviderStore interface {
	List(
		ctx context.Context,
		orgID *string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.ModelProvider], error)
	Create(ctx context.Context, provider *models.ModelProvider) error
	Get(ctx context.Context, id string) (*models.ModelProvider, error)
}
