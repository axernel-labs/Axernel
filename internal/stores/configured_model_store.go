package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ConfiguredModelStore interface {
	List(
		ctx context.Context,
		orgID *string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.ConfiguredModel], error)
	Create(ctx context.Context, model *models.ConfiguredModel) error
	Get(ctx context.Context, id string) (*models.ConfiguredModel, error)
	GetByProviderAndName(ctx context.Context, providerID string, name string) (*models.ConfiguredModel, error)
	UpdateSpec(ctx context.Context, model *models.ConfiguredModel) error
	GetAvailableForOrganisation(ctx context.Context, organisationID, modelID string) (*models.ConfiguredModel, error)
}
