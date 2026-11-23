package pgstore

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm/clause"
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

func (s *refreshTokenStore) RevokeActive(
	ctx context.Context, tokenHash string, revokedAt time.Time,
) (*models.RefreshToken, error) {
	database := s.sessionFactory.New(ctx)
	var token models.RefreshToken
	result := database.Model(&token).
		Clauses(clause.Returning{}).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, revokedAt).
		Update("revoked_at", revokedAt)
	if result.Error != nil {
		return nil, translateDatabaseError("revoke refresh token", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, apperrors.NotFound("Refresh token not found.")
	}
	return &token, nil
}

func (s *refreshTokenStore) RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error {
	database := s.sessionFactory.New(ctx)
	err := database.Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
	if err != nil {
		return translateDatabaseError("revoke user refresh tokens", err)
	}
	return nil
}
