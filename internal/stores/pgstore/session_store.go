package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type SessionStoreSpec struct {
	SessionFactory db.SessionFactory
}

type sessionStore struct {
	sessionFactory db.SessionFactory
}

func NewSessionStore(spec SessionStoreSpec) stores.SessionStore {
	return &sessionStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *sessionStore) Create(
	ctx context.Context,
	session *models.Session,
) (*models.Session, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(session).Error; err != nil {
		return nil, translateDatabaseError("create session", err)
	}

	return session, nil
}

func (s *sessionStore) Get(
	ctx context.Context,
	sessionID string,
) (*models.Session, error) {
	database := s.sessionFactory.New(ctx)

	var session models.Session
	err := database.Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		return nil, translateDatabaseError("get session", err)
	}

	return &session, nil
}
