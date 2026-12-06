package pgstore

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

type APITokenStoreSpec struct {
	SessionFactory db.SessionFactory
}

type apiTokenStore struct {
	sessionFactory db.SessionFactory
}

func NewAPITokenStore(spec APITokenStoreSpec) stores.APITokenStore {
	return &apiTokenStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *apiTokenStore) Create(ctx context.Context, token *models.APIToken) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(token).Error; err != nil {
		return translateDatabaseError("create api token", err)
	}
	return nil
}

func (s *apiTokenStore) ListForOwner(
	ctx context.Context, organisationID, ownerUserID string, params stores.ListParams,
) (*stores.PaginatedResult[models.APIToken], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.APIToken{}).
		Preload("ProjectScopes").
		Where("org_id = ? AND owner_user_id = ?", organisationID, ownerUserID).
		Order("created_at DESC, id DESC")
	return paginate[models.APIToken](query, params)
}

func (s *apiTokenStore) RevokeForOwner(
	ctx context.Context, organisationID, ownerUserID, tokenID string, revokedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.APIToken{}).
		Where("id = ? AND org_id = ? AND owner_user_id = ?", tokenID, organisationID, ownerUserID).
		Update("revoked_at", gorm.Expr("COALESCE(revoked_at, ?)", revokedAt))
	if result.Error != nil {
		return translateDatabaseError("revoke api token", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("revoke api token", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *apiTokenStore) RevokeAllForOwner(
	ctx context.Context, organisationID, ownerUserID string, revokedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)
	err := database.Model(&models.APIToken{}).
		Where("org_id = ? AND owner_user_id = ? AND revoked_at IS NULL", organisationID, ownerUserID).
		Update("revoked_at", revokedAt).Error
	if err != nil {
		return translateDatabaseError("revoke owner api tokens", err)
	}
	return nil
}
