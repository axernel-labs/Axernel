package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type ComputeProviderStoreSpec struct {
	SessionFactory db.SessionFactory
}

type computeProviderStore struct {
	sessionFactory db.SessionFactory
}

func NewComputeProviderStore(spec ComputeProviderStoreSpec) stores.ComputeProviderStore {
	return &computeProviderStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *computeProviderStore) Create(
	ctx context.Context,
	provider *models.ComputeProvider,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(provider).Error; err != nil {
		return nil, translateDatabaseError("create compute provider", err)
	}

	return provider, nil
}

func (s *computeProviderStore) Get(
	ctx context.Context,
	providerID string,
) (*models.ComputeProvider, error) {
	database := s.sessionFactory.New(ctx)

	var provider models.ComputeProvider
	err := database.Where("id = ?", providerID).First(&provider).Error
	if err != nil {
		return nil, translateDatabaseError("get compute provider", err)
	}

	return &provider, nil
}
