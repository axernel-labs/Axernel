package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm/clause"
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

func (s *modelProviderStore) List(
	ctx context.Context,
	orgID *string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ModelProvider], error) {
	tx := s.sessionFactory.New(ctx)
	query := tx.Model(&models.ModelProvider{}).Order("created_at ASC, id ASC")
	if orgID == nil {
		query = query.Where("org_id IS NULL")
	} else {
		query = query.Where("org_id = ?", *orgID)
	}
	query = applyResourceAccess(query, clause.Column{Table: modelProvidersTable, Name: resourceIDColumn}, access)
	return paginate[models.ModelProvider](query, params)
}
