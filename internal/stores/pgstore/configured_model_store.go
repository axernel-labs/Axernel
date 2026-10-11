package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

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

	if err := database.Create(model).Error; err != nil {
		return translateDatabaseError("create configured model", err)
	}
	return nil
}

func (s *configuredModelStore) Get(ctx context.Context, id string) (*models.ConfiguredModel, error) {
	database := s.sessionFactory.New(ctx)

	var model models.ConfiguredModel
	err := database.Where("id = ?", id).First(&model).Error

	if err != nil {
		return nil, translateDatabaseError("get configured model", err)
	}
	return &model, nil
}
