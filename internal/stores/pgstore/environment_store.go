package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type EnvironmentStoreSpec struct {
	SessionFactory db.SessionFactory
}

type environmentStore struct {
	sessionFactory db.SessionFactory
}

func NewEnvironmentStore(spec EnvironmentStoreSpec) stores.EnvironmentStore {
	return &environmentStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *environmentStore) Create(ctx context.Context, environment *models.Environment) error {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(environment).Error; err != nil {
		return translateDatabaseError("create environment", err)
	}
	return nil
}

func (s *environmentStore) Get(ctx context.Context, id string) (*models.Environment, error) {
	database := s.sessionFactory.New(ctx)

	var environment models.Environment
	err := database.Where("id = ?", id).First(&environment).Error
	if err != nil {
		return nil, translateDatabaseError("get environment", err)
	}

	return &environment, nil
}
