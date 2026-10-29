package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RunStoreSpec struct {
	SessionFactory db.SessionFactory
}

type runStore struct {
	sessionFactory db.SessionFactory
}

func NewRunStore(spec RunStoreSpec) stores.RunStore {
	return &runStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *runStore) Create(
	ctx context.Context,
	run *models.Run,
) (*models.Run, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(run).Error; err != nil {
		return nil, translateDatabaseError("create run", err)
	}

	return run, nil
}

func (s *runStore) Get(
	ctx context.Context,
	runID string,
) (*models.Run, error) {
	database := s.sessionFactory.New(ctx)

	var run models.Run
	err := database.Where("id = ?", runID).First(&run).Error
	if err != nil {
		return nil, translateDatabaseError("get run", err)
	}

	return &run, nil
}

func (s *runStore) HasUnfinishedRun(ctx context.Context, sessionID string) (bool, error) {
	database := s.sessionFactory.New(ctx)

	var exists bool
	err := database.Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM runs
			WHERE session_id = ?
				AND NOT EXISTS (
					SELECT 1
					FROM jsonb_array_elements(
						COALESCE(status->'conditions', '[]'::jsonb)
					) AS condition
					WHERE condition->>'type' = ?
						AND condition->>'status' = ?
				)
		)
	`,
		sessionID,
		models.RunCompletedCondition,
		metav1.ConditionTrue,
	).Scan(&exists).Error
	if err != nil {
		return false, translateDatabaseError("check unfinished session runs", err)
	}

	return exists, nil
}

func (s *runStore) GetByIdempotencyKey(
	ctx context.Context,
	sessionID string,
	idempotencyKey string,
) (*models.Run, error) {
	database := s.sessionFactory.New(ctx)

	var run models.Run
	err := database.
		Where("session_id = ? AND idempotency_key = ?", sessionID, idempotencyKey).
		First(&run).
		Error
	if err != nil {
		return nil, translateDatabaseError("get run by idempotency key", err)
	}

	return &run, nil
}
