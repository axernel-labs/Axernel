package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ModelProviderStore interface {
	ListUnsynchronizedIDs(ctx context.Context) ([]string, error)
	List(
		ctx context.Context,
		orgID *string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.ModelProvider], error)
	Create(ctx context.Context, provider *models.ModelProvider) error
	Get(ctx context.Context, id string) (*models.ModelProvider, error)
	GetPlatformProviderByName(ctx context.Context, name string) (*models.ModelProvider, error)
	GetForUpdate(ctx context.Context, providerID string) (*models.ModelProvider, error)
	UpdateGenerationAndStatus(ctx context.Context, provider *models.ModelProvider) error
	RecordGatewaySyncStatus(
		ctx context.Context,
		providerID string,
		generation int64,
		status models.ModelProviderStatus,
	) (bool, error)
}
