package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type SessionMCPCredentialsStoreSpec struct {
	SessionFactory db.SessionFactory
}

type sessionMCPCredentialsStore struct {
	sessionFactory db.SessionFactory
}

func NewSessionMCPCredentialsStore(spec SessionMCPCredentialsStoreSpec) stores.SessionMCPCredentialsStore {
	return &sessionMCPCredentialsStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *sessionMCPCredentialsStore) Create(
	ctx context.Context,
	credentials *models.SessionMCPCredentials,
) (*models.SessionMCPCredentials, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(credentials).Error; err != nil {
		return nil, translateDatabaseError("create session MCP credentials", err)
	}

	return credentials, nil
}

func (s *sessionMCPCredentialsStore) ListForSession(
	ctx context.Context,
	sessionID string,
) ([]models.SessionMCPCredentials, error) {
	database := s.sessionFactory.New(ctx)

	credentials := make([]models.SessionMCPCredentials, 0)
	err := database.
		Where("session_id = ?", sessionID).
		Order("connection_id ASC").
		Find(&credentials).
		Error
	if err != nil {
		return nil, translateDatabaseError("list session MCP credentials", err)
	}

	return credentials, nil
}
