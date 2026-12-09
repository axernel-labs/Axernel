package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ComputeProviderStore interface {
	Create(ctx context.Context, provider *models.ComputeProvider) (*models.ComputeProvider, error)
	Get(ctx context.Context, providerID string) (*models.ComputeProvider, error)
	List(
		ctx context.Context,
		orgID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.ComputeProvider], error)
	UpdateName(ctx context.Context, orgID, providerID, name string) (*models.ComputeProvider, error)
	GetPlatformProviderByName(ctx context.Context, name string) (*models.ComputeProvider, error)
	UpdatePlatform(ctx context.Context, provider *models.ComputeProvider) (*models.ComputeProvider, error)
	ClearDefault(ctx context.Context, orgID *string) error
	SetDefault(ctx context.Context, providerID string) error
	GetDefault(ctx context.Context, orgID *string) (*models.ComputeProvider, error)
	GetAvailableForOrganisation(ctx context.Context, orgID string, providerID string) (*models.ComputeProvider, error)
}
