package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=configured_model_store.go -destination=../mocks/mock_configured_model_store.go -package=mocks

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
	ListActiveForProvider(ctx context.Context, providerID string) ([]models.ConfiguredModel, error)
	UpdateSpec(ctx context.Context, model *models.ConfiguredModel) error
	GetAvailableForOrganisation(ctx context.Context, organisationID, modelID string) (*models.ConfiguredModel, error)
	GetForUpdate(ctx context.Context, id string) (*models.ConfiguredModel, error)
	UpdateDeletionTimestamp(ctx context.Context, modelID string, requestedAt time.Time) error
}
