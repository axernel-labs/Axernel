package pgstore

import (
	"context"
	"time"

	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
)

type RunCheckpointStoreSpec struct {
	SessionFactory db.SessionFactory
}

type runCheckpointStore struct {
	sessionFactory db.SessionFactory
}

func NewRunCheckpointStore(spec RunCheckpointStoreSpec) stores.RunCheckpointStore {
	return &runCheckpointStore{sessionFactory: spec.SessionFactory}
}

func (s *runCheckpointStore) Create(ctx context.Context, checkpoint *models.RunCheckpoint) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(checkpoint).Error; err != nil {
		return translateDatabaseError("create run checkpoint", err)
	}
	return nil
}

func (s *runCheckpointStore) Get(ctx context.Context, runID string) (*models.RunCheckpoint, error) {
	database := s.sessionFactory.New(ctx)
	var checkpoint models.RunCheckpoint
	if err := database.Where("run_id = ?", runID).First(&checkpoint).Error; err != nil {
		return nil, translateDatabaseError("get run checkpoint", err)
	}
	return &checkpoint, nil
}

func (s *runCheckpointStore) ListByRunIDs(ctx context.Context, runIDs []string) ([]models.RunCheckpoint, error) {
	database := s.sessionFactory.New(ctx)
	var checkpoints []models.RunCheckpoint
	if err := database.Where("run_id IN ?", runIDs).Find(&checkpoints).Error; err != nil {
		return nil, translateDatabaseError("list run checkpoints", err)
	}
	return checkpoints, nil
}

func (s *runCheckpointStore) ListForDeletion(
	ctx context.Context,
	sessionID string,
	keep int32,
) ([]models.RunCheckpoint, error) {
	var checkpoints []models.RunCheckpoint
	err := s.sessionFactory.New(ctx).
		Where("session_id = ? AND deleted_at IS NULL", sessionID).
		Order("created_at DESC, run_id DESC").
		Offset(int(keep)).
		Find(&checkpoints).Error
	if err != nil {
		return nil, translateDatabaseError("list checkpoints for deletion", err)
	}
	return checkpoints, nil
}

func (s *runCheckpointStore) Delete(ctx context.Context, runID string) error {
	err := s.sessionFactory.New(ctx).
		Model(&models.RunCheckpoint{}).
		Where("run_id = ? AND deleted_at IS NULL", runID).
		Update("deleted_at", time.Now().UTC()).Error
	if err != nil {
		return translateDatabaseError("delete run checkpoint", err)
	}
	return nil
}

func (s *runCheckpointStore) ListSessionIDsPendingDeletion(ctx context.Context) ([]string, error) {
	var sessionIDs []string
	err := s.sessionFactory.New(ctx).Raw(`
		SELECT c.session_id
		FROM run_checkpoints c
		JOIN sessions s ON s.id = c.session_id
		JOIN projects p ON p.id = s.project_id
		WHERE c.deleted_at IS NULL AND p.checkpoint_retention_count > 0
		GROUP BY c.session_id, p.checkpoint_retention_count
		HAVING COUNT(*) > p.checkpoint_retention_count
	`).Scan(&sessionIDs).Error
	if err != nil {
		return nil, translateDatabaseError("list sessions pending checkpoint deletion", err)
	}
	return sessionIDs, nil
}
