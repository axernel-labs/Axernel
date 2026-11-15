package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type RunMCPCredentialsStoreSpec struct {
	SessionFactory db.SessionFactory
}

type runMCPCredentialsStore struct {
	sessionFactory db.SessionFactory
}

func NewRunMCPCredentialsStore(spec RunMCPCredentialsStoreSpec) stores.RunMCPCredentialsStore {
	return &runMCPCredentialsStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *runMCPCredentialsStore) Create(
	ctx context.Context,
	credentials *models.RunMCPCredentials,
) (*models.RunMCPCredentials, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(credentials).Error; err != nil {
		return nil, translateDatabaseError("create run MCP credentials", err)
	}

	return credentials, nil
}

func (s *runMCPCredentialsStore) ListForRun(
	ctx context.Context,
	runID string,
) ([]models.RunMCPCredentials, error) {
	database := s.sessionFactory.New(ctx)

	credentials := make([]models.RunMCPCredentials, 0)
	err := database.
		Where("run_id = ?", runID).
		Order("connection_id ASC").
		Find(&credentials).
		Error
	if err != nil {
		return nil, translateDatabaseError("list run MCP credentials", err)
	}

	return credentials, nil
}

func (s *runMCPCredentialsStore) Delete(ctx context.Context, credentialsID string) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Delete(&models.RunMCPCredentials{}, "id = ?", credentialsID).Error; err != nil {
		return translateDatabaseError("delete run MCP credentials", err)
	}
	return nil
}
