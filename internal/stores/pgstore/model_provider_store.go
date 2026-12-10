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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const modelProvidersTable = "model_providers"

type ModelProviderStoreSpec struct {
	SessionFactory db.SessionFactory
}

type modelProviderStore struct {
	sessionFactory db.SessionFactory
}

func NewModelProviderStore(spec ModelProviderStoreSpec) stores.ModelProviderStore {
	return &modelProviderStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *modelProviderStore) Create(ctx context.Context, provider *models.ModelProvider) error {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(provider).Error; err != nil {
		return translateDatabaseError("create model provider", err)
	}
	return nil
}

func (s *modelProviderStore) Get(ctx context.Context, id string) (*models.ModelProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ModelProvider
	err := database.Where("id = ?", id).First(&provider).Error

	if err != nil {
		return nil, translateDatabaseError("get model provider", err)
	}
	return &provider, nil
}

func (s *modelProviderStore) GetPlatformProviderByName(
	ctx context.Context,
	name string,
) (*models.ModelProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ModelProvider
	err := database.
		Where("org_id IS NULL").
		Where("name = ?", name).
		First(&provider).
		Error
	if err != nil {
		return nil, translateDatabaseError("get platform model provider by name", err)
	}

	return &provider, nil
}

func (s *modelProviderStore) UpdateName(ctx context.Context, providerID, name string) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ModelProvider{}).
		Where("id = ?", providerID).
		Update("name", name)
	if result.Error != nil {
		return translateDatabaseError("update model provider name", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update model provider name", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *modelProviderStore) UpdateDeletionTimestamp(
	ctx context.Context,
	providerID string,
	requestedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ModelProvider{}).
		Where("id = ?", providerID).
		Update("deletion_timestamp", requestedAt)
	if result.Error != nil {
		return translateDatabaseError("update model provider deletion timestamp", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update model provider deletion timestamp", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *modelProviderStore) ListRetiringIDs(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	var providerIDs []string
	err := database.
		Model(&models.ModelProvider{}).
		Where("deletion_timestamp IS NOT NULL").
		Where("deleted_at IS NULL").
		Order("id ASC").
		Pluck("id", &providerIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list retiring model providers", err)
	}

	return providerIDs, nil
}

func (s *modelProviderStore) ClearCredentialSecret(ctx context.Context, providerID string) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ModelProvider{}).
		Where("id = ?", providerID).
		Update("credential_secret_id", nil)
	if result.Error != nil {
		return translateDatabaseError("clear model provider credential secret", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("clear model provider credential secret", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *modelProviderStore) SoftDelete(ctx context.Context, providerID string, deletedAt time.Time) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ModelProvider{}).
		Where("id = ?", providerID).
		Where("deleted_at IS NULL").
		Update("deleted_at", deletedAt)
	if result.Error != nil {
		return translateDatabaseError("soft delete model provider", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("soft delete model provider", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *modelProviderStore) GetForUpdate(
	ctx context.Context,
	providerID string,
) (*models.ModelProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ModelProvider
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Where("id = ?", providerID).
		First(&provider).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock model provider", err)
	}

	return &provider, nil
}

func (s *modelProviderStore) UpdateGenerationAndStatus(
	ctx context.Context,
	provider *models.ModelProvider,
) error {
	database := s.sessionFactory.New(ctx)

	err := database.
		Model(provider).
		Select("Generation", "Status").
		Updates(provider).
		Error
	if err != nil {
		return translateDatabaseError("update model provider generation and status", err)
	}

	return nil
}

func (s *modelProviderStore) RecordStatus(
	ctx context.Context,
	providerID string,
	generation int64,
	status models.ModelProviderStatus,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.ModelProvider{}).
		Where("id = ? AND generation = ?", providerID, generation).
		Select("Status").
		Updates(&models.ModelProvider{Status: status})
	if result.Error != nil {
		return false, translateDatabaseError(
			"update model provider status",
			result.Error,
		)
	}

	return result.RowsAffected > 0, nil
}

func (s *modelProviderStore) ListUnsynchronizedIDs(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	synchronizedCondition := database.
		Table(`
			jsonb_array_elements(
				COALESCE(model_providers.status->'conditions', '[]'::jsonb)
			) AS condition
		`).
		Select("1").
		Where("condition->>'type' = ?", models.ModelProviderGatewaySyncedCondition).
		Where("condition->>'status' = ?", metav1.ConditionTrue).
		Where("condition->>'observedGeneration' = model_providers.generation::text")

	var providerIDs []string
	err := database.
		Model(&models.ModelProvider{}).
		Where("deletion_timestamp IS NULL").
		Where("NOT EXISTS (?)", synchronizedCondition).
		Order("id ASC").
		Pluck("id", &providerIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list unsynchronized model providers", err)
	}

	return providerIDs, nil
}

func (s *modelProviderStore) ListUncheckedCredentialIDs(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	synchronizedCondition := database.
		Table(`
			jsonb_array_elements(
				COALESCE(model_providers.status->'conditions', '[]'::jsonb)
			) AS condition
		`).
		Select("1").
		Where("condition->>'type' = ?", models.ModelProviderGatewaySyncedCondition).
		Where("condition->>'status' = ?", metav1.ConditionTrue).
		Where("condition->>'observedGeneration' = model_providers.generation::text")

	checkedCondition := database.
		Table(`
			jsonb_array_elements(
				COALESCE(model_providers.status->'conditions', '[]'::jsonb)
			) AS condition
		`).
		Select("1").
		Where("condition->>'type' = ?", models.ModelProviderCredentialsVerifiedCondition).
		Where("condition->>'reason' <> ?", models.ModelProviderReasonCredentialsCheckRetrying).
		Where("condition->>'observedGeneration' = model_providers.generation::text")

	var providerIDs []string
	err := database.
		Model(&models.ModelProvider{}).
		Where("deletion_timestamp IS NULL").
		Where("EXISTS (?)", synchronizedCondition).
		Where("NOT EXISTS (?)", checkedCondition).
		Order("id ASC").
		Pluck("id", &providerIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list model providers with unchecked credentials", err)
	}

	return providerIDs, nil
}

func (s *modelProviderStore) List(
	ctx context.Context,
	orgID *string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ModelProvider], error) {
	tx := s.sessionFactory.New(ctx)
	query := tx.Model(&models.ModelProvider{}).Order("created_at ASC, id ASC")
	query = query.Where("deletion_timestamp IS NULL")
	if orgID == nil {
		query = query.Where("org_id IS NULL")
	} else {
		query = query.Where("(org_id IS NULL OR org_id = ?)", *orgID)
	}
	query = applyResourceAccess(query, clause.Column{Table: modelProvidersTable, Name: resourceIDColumn}, access)
	return paginate[models.ModelProvider](query, params)
}
