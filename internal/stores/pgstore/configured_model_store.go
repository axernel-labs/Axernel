package pgstore

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const configuredModelsTable = "configured_models"

type ConfiguredModelStoreSpec struct {
	SessionFactory db.SessionFactory
}

type configuredModelStore struct {
	sessionFactory db.SessionFactory
}

func NewConfiguredModelStore(spec ConfiguredModelStoreSpec) stores.ConfiguredModelStore {
	return &configuredModelStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *configuredModelStore) Create(ctx context.Context, model *models.ConfiguredModel) error {
	database := s.sessionFactory.New(ctx)

	if err := database.Omit(clause.Associations).Create(model).Error; err != nil {
		return translateDatabaseError("create configured model", err)
	}
	return nil
}

func (s *configuredModelStore) Get(ctx context.Context, id string) (*models.ConfiguredModel, error) {
	database := s.sessionFactory.New(ctx)

	var model models.ConfiguredModel
	err := database.Preload("Provider").Where("id = ?", id).First(&model).Error

	if err != nil {
		return nil, translateDatabaseError("get configured model", err)
	}
	return &model, nil
}

func (s *configuredModelStore) GetByProviderAndName(
	ctx context.Context,
	providerID string,
	name string,
) (*models.ConfiguredModel, error) {
	database := s.sessionFactory.New(ctx)

	var model models.ConfiguredModel
	err := database.
		Preload("Provider").
		Where("provider_id = ?", providerID).
		Where("name = ?", name).
		Where("deletion_timestamp IS NULL").
		First(&model).
		Error
	if err != nil {
		return nil, translateDatabaseError("get configured model by provider and name", err)
	}

	return &model, nil
}

func (s *configuredModelStore) ListActiveForProvider(
	ctx context.Context,
	providerID string,
) ([]models.ConfiguredModel, error) {
	database := s.sessionFactory.New(ctx)

	var configuredModels []models.ConfiguredModel
	err := database.
		Where("provider_id = ?", providerID).
		Where("deletion_timestamp IS NULL").
		Order("created_at").
		Find(&configuredModels).
		Error
	if err != nil {
		return nil, translateDatabaseError("list active configured models for provider", err)
	}

	return configuredModels, nil
}

func (s *configuredModelStore) UpdateSpec(
	ctx context.Context,
	model *models.ConfiguredModel,
) error {
	database := s.sessionFactory.New(ctx)

	err := database.
		Model(model).
		Select("Spec").
		Updates(model).
		Error
	if err != nil {
		return translateDatabaseError("update configured model specification", err)
	}

	return nil
}

func (s *configuredModelStore) GetAvailableForOrganisation(
	ctx context.Context,
	organisationID, modelID string,
) (*models.ConfiguredModel, error) {
	database := s.sessionFactory.New(ctx)

	var model models.ConfiguredModel
	err := database.
		Preload("Provider").
		Select("configured_models.*").
		Joins("JOIN model_providers ON model_providers.id = configured_models.provider_id").
		Where("configured_models.id = ?", modelID).
		Where("model_providers.deletion_timestamp IS NULL").
		Where("configured_models.deletion_timestamp IS NULL").
		Where(
			"(model_providers.org_id IS NULL OR model_providers.org_id = ?)",
			organisationID,
		).
		First(&model).Error
	if err != nil {
		return nil, translateDatabaseError("get available configured model", err)
	}

	return &model, nil
}

func (s *configuredModelStore) List(
	ctx context.Context,
	orgID *string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ConfiguredModel], error) {
	tx := s.sessionFactory.New(ctx)
	query := tx.Model(&models.ConfiguredModel{}).
		Preload("Provider").
		Select("configured_models.*").
		Joins("JOIN model_providers ON model_providers.id = configured_models.provider_id").
		Where("model_providers.deletion_timestamp IS NULL").
		Where("configured_models.deletion_timestamp IS NULL").
		Order("configured_models.created_at ASC, configured_models.id ASC")
	if orgID == nil {
		query = query.Where("model_providers.org_id IS NULL")
	} else {
		query = query.Where("(model_providers.org_id IS NULL OR model_providers.org_id = ?)", *orgID)
	}
	query = applyResourceAccess(query, clause.Column{Table: configuredModelsTable, Name: resourceIDColumn}, access)
	return paginate[models.ConfiguredModel](query, params)
}

func (s *configuredModelStore) GetForUpdate(ctx context.Context, id string) (*models.ConfiguredModel, error) {
	database := s.sessionFactory.New(ctx)

	var model models.ConfiguredModel
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Preload("Provider").
		Where("id = ?", id).
		First(&model).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock configured model", err)
	}
	return &model, nil
}

func (s *configuredModelStore) UpdateDeletionTimestamp(
	ctx context.Context,
	modelID string,
	requestedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ConfiguredModel{}).
		Where("id = ?", modelID).
		Update("deletion_timestamp", requestedAt)
	if result.Error != nil {
		return translateDatabaseError("update configured model deletion timestamp", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update configured model deletion timestamp", gorm.ErrRecordNotFound)
	}

	return nil
}
