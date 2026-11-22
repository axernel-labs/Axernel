package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type RefreshTokenStoreSpec struct {
	SessionFactory db.SessionFactory
}

type refreshTokenStore struct {
	sessionFactory db.SessionFactory
}

func NewRefreshTokenStore(spec RefreshTokenStoreSpec) stores.RefreshTokenStore {
	return &refreshTokenStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *refreshTokenStore) Create(ctx context.Context, token *models.RefreshToken) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(token).Error; err != nil {
		return translateDatabaseError("create refresh token", err)
	}
	return nil
}
