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

type CLILoginAttemptStoreSpec struct {
	SessionFactory db.SessionFactory
}

type cliLoginAttemptStore struct {
	sessionFactory db.SessionFactory
}

func NewCLILoginAttemptStore(spec CLILoginAttemptStoreSpec) stores.CLILoginAttemptStore {
	return &cliLoginAttemptStore{sessionFactory: spec.SessionFactory}
}

func (s *cliLoginAttemptStore) Create(ctx context.Context, attempt models.CLILoginAttempt) error {
	if err := s.sessionFactory.New(ctx).Create(&attempt).Error; err != nil {
		return translateDatabaseError("create CLI login attempt", err)
	}
	return nil
}

func (s *cliLoginAttemptStore) GetForUpdate(ctx context.Context, deviceCodeHash string) (*models.CLILoginAttempt, error) {
	var attempt models.CLILoginAttempt
	err := s.sessionFactory.New(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("device_code_hash = ? AND expires_at > CURRENT_TIMESTAMP", deviceCodeHash).
		Take(&attempt).Error
	if err != nil {
		return nil, translateDatabaseError("lock CLI login attempt", err)
	}
	return &attempt, nil
}

func (s *cliLoginAttemptStore) Delete(ctx context.Context, deviceCodeHash string) error {
	result := s.sessionFactory.New(ctx).
		Where("device_code_hash = ?", deviceCodeHash).
		Delete(&models.CLILoginAttempt{})
	if result.Error != nil {
		return translateDatabaseError("delete CLI login attempt", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("CLI login attempt not found.")
	}
	return nil
}

func (s *cliLoginAttemptStore) RecordApproval(ctx context.Context, userCodeHash string, approval models.CLILoginApproval) error {
	return s.updatePendingAttempt(ctx, userCodeHash, models.CLILoginAttempt{Approval: &approval})
}

func (s *cliLoginAttemptStore) RecordDecline(ctx context.Context, userCodeHash string, declinedAt time.Time) error {
	return s.updatePendingAttempt(ctx, userCodeHash, models.CLILoginAttempt{DeclinedAt: &declinedAt})
}

func (s *cliLoginAttemptStore) updatePendingAttempt(
	ctx context.Context, userCodeHash string, update models.CLILoginAttempt,
) error {
	result := s.sessionFactory.New(ctx).Model(&models.CLILoginAttempt{}).
		Where("user_code_hash = ? AND expires_at > CURRENT_TIMESTAMP", userCodeHash).
		Where("approval IS NULL AND declined_at IS NULL").
		Updates(update)
	if result.Error != nil {
		return translateDatabaseError("update pending CLI login", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("Pending CLI login not found.")
	}
	return nil
}

func (s *cliLoginAttemptStore) DeleteExpired(ctx context.Context, now time.Time) error {
	err := s.sessionFactory.New(ctx).Where("expires_at <= ?", now).Delete(&models.CLILoginAttempt{}).Error
	if err != nil {
		return translateDatabaseError("delete expired CLI login attempts", err)
	}
	return nil
}
