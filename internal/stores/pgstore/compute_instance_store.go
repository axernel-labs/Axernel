package pgstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ComputeInstanceStoreSpec struct {
	SessionFactory db.SessionFactory
}

type computeInstanceStore struct {
	sessionFactory db.SessionFactory
}

func NewComputeInstanceStore(spec ComputeInstanceStoreSpec) stores.ComputeInstanceStore {
	return &computeInstanceStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *computeInstanceStore) Create(
	ctx context.Context,
	instance *models.ComputeInstance,
) (*models.ComputeInstance, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(instance).Error; err != nil {
		return nil, translateDatabaseError("create compute instance", err)
	}

	return instance, nil
}

func (s *computeInstanceStore) Get(
	ctx context.Context,
	instanceID string,
) (*models.ComputeInstance, error) {
	database := s.sessionFactory.New(ctx)

	var instance models.ComputeInstance
	err := database.Where("id = ?", instanceID).First(&instance).Error
	if err != nil {
		return nil, translateDatabaseError("get compute instance", err)
	}

	return &instance, nil
}

func (s *computeInstanceStore) GetForUpdate(
	ctx context.Context,
	instanceID string,
) (*models.ComputeInstance, error) {
	database := s.sessionFactory.New(ctx)
	var instance models.ComputeInstance
	err := database.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", instanceID).
		First(&instance).Error
	if err != nil {
		return nil, translateDatabaseError("get compute instance for update", err)
	}
	return &instance, nil
}

func (s *computeInstanceStore) UpdateStatus(
	ctx context.Context,
	instanceID string,
	status models.ComputeInstanceStatus,
) error {
	database := s.sessionFactory.New(ctx)

	encodedStatus, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("encode compute instance status: %w", err)
	}

	updates := map[string]any{
		"status": gorm.Expr(
			"status || (?::jsonb - 'idleSince' - 'expiresAt')",
			string(encodedStatus),
		),
	}

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ?", instanceID).
		Updates(updates)
	if result.Error != nil {
		return translateDatabaseError("update compute instance status", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update compute instance status", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *computeInstanceStore) ListReconcilableIDs(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	var instanceIDs []string
	err := database.Model(&models.ComputeInstance{}).
		Where(
			"COALESCE(status->>'phase', '') <> ? OR active_run_id IS NOT NULL",
			models.ComputeInstanceGone,
		).
		Order("id").
		Pluck("id", &instanceIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list reconcilable compute instances", err)
	}
	return instanceIDs, nil
}

func (s *computeInstanceStore) HasLiveForProvider(ctx context.Context, providerID string) (bool, error) {
	var exists bool
	err := s.sessionFactory.New(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM compute_instances
			WHERE provider_id = ?
				AND COALESCE(status->>'providerResourceId', '') <> ''
				AND COALESCE(status->>'phase', '') <> ?
		)
	`,
		providerID,
		models.ComputeInstanceGone,
	).Scan(&exists).Error
	if err != nil {
		return false, translateDatabaseError("find live compute instances for provider", err)
	}
	return exists, nil
}

func (s *computeInstanceStore) ClaimForRun(
	ctx context.Context,
	instanceID string,
	runID string,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ?", instanceID).
		Where("deletion_timestamp IS NULL").
		Where("active_run_id IS NULL OR active_run_id = ?", runID).
		Updates(map[string]any{
			"active_run_id": runID,
			"status":        gorm.Expr("status - 'idleSince'"),
		})
	if result.Error != nil {
		return false, translateDatabaseError(
			"claim compute instance for run",
			result.Error,
		)
	}

	return result.RowsAffected > 0, nil
}

func (s *computeInstanceStore) ClearRunClaim(ctx context.Context, instanceID string) (bool, error) {
	result := s.sessionFactory.New(ctx).
		Model(&models.ComputeInstance{}).
		Where("id = ? AND active_run_id IS NOT NULL", instanceID).
		Update("active_run_id", nil)
	if result.Error != nil {
		return false, translateDatabaseError("clear compute instance run claim", result.Error)
	}
	return result.RowsAffected > 0, nil
}

func (s *computeInstanceStore) ReleaseFromRun(
	ctx context.Context,
	instanceID string,
	runID string,
	idleSince time.Time,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ? AND active_run_id = ?", instanceID, runID).
		Updates(map[string]any{
			"active_run_id": nil,
			"status": gorm.Expr(
				"jsonb_set(status, '{idleSince}', to_jsonb(?::text))",
				idleSince.Format(time.RFC3339Nano),
			),
		})
	if result.Error != nil {
		return false, translateDatabaseError(
			"release compute instance from run",
			result.Error,
		)
	}

	return result.RowsAffected > 0, nil
}

func (s *computeInstanceStore) MarkForDeletionIfStillIdle(
	ctx context.Context,
	instanceID string,
	observedIdleSince time.Time,
	deletionTimestamp time.Time,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ?", instanceID).
		Where("deletion_timestamp IS NULL").
		Where("active_run_id IS NULL").
		Where(
			"status->>'idleSince' = ?",
			observedIdleSince.Format(time.RFC3339Nano),
		).
		Update("deletion_timestamp", deletionTimestamp)
	if result.Error != nil {
		return false, translateDatabaseError(
			"mark idle compute instance for deletion",
			result.Error,
		)
	}

	return result.RowsAffected > 0, nil
}

func (s *computeInstanceStore) MarkForDeletionIfUnclaimed(
	ctx context.Context,
	instanceID string,
	requestedAt time.Time,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ?", instanceID).
		Where("active_run_id IS NULL").
		Update("deletion_timestamp", gorm.Expr("COALESCE(deletion_timestamp, ?)", requestedAt))
	if result.Error != nil {
		return false, translateDatabaseError("mark unclaimed compute instance for deletion", result.Error)
	}

	return result.RowsAffected > 0, nil
}

func (s *computeInstanceStore) MarkForDeletionIfUnclaimedOrOwnedByRun(
	ctx context.Context,
	instanceID string,
	runID string,
	requestedAt time.Time,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	preserveExistingTimestamp := gorm.Expr(
		"COALESCE(deletion_timestamp, ?)",
		requestedAt,
	)

	result := database.Model(&models.ComputeInstance{}).
		Where("id = ?", instanceID).
		Where("active_run_id IS NULL OR active_run_id = ?", runID).
		Update("deletion_timestamp", preserveExistingTimestamp)

	if result.Error != nil {
		return false, translateDatabaseError(
			"mark compute instance for deletion",
			result.Error,
		)
	}

	return result.RowsAffected > 0, nil
}
