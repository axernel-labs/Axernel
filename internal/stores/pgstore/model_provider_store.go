package pgstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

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
		return fmt.Errorf("create model provider: %w", err)
	}
	return nil
}

func (s *modelProviderStore) Get(ctx context.Context, id string) (*models.ModelProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ModelProvider
	err := database.Where("id = ?", id).First(&provider).Error

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, apperrors.ErrNotFound
	case err != nil:
		return nil, fmt.Errorf("get model provider: %w", err)
	default:
		return &provider, nil
	}
}
