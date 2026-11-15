package pgstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/auth"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	rowLockStrengthUpdate = "UPDATE"
	sessionsTable         = "sessions"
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

func (s *sessionStore) List(
	ctx context.Context,
	projectID string,
	metadata map[string]string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Session], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.Session{}).
		Where("project_id = ?", projectID).
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(
		query,
		clause.Column{Table: sessionsTable, Name: resourceIDColumn},
		access,
	)

	if len(metadata) > 0 {
		encodedMetadata, err := json.Marshal(metadata)
		if err != nil {
			return nil, fmt.Errorf("encode session metadata filter: %w", err)
		}
		query = query.Where("metadata @> ?::jsonb", string(encodedMetadata))
	}

	return paginate[models.Session](query, params)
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

func (s *sessionStore) GetForUpdate(
	ctx context.Context,
	sessionID string,
) (*models.Session, error) {
	database := s.sessionFactory.New(ctx)

	var session models.Session
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Where("id = ?", sessionID).
		First(&session).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock session for update", err)
	}

	return &session, nil
}

func (s *sessionStore) SetCurrentComputeInstance(
	ctx context.Context,
	sessionID string,
	instanceID string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.Session{}).
		Where("id = ?", sessionID).
		Update("status", gorm.Expr(
			"jsonb_set(status, '{currentComputeInstanceId}', to_jsonb(?::text))",
			instanceID,
		))
	if result.Error != nil {
		return translateDatabaseError("set session current compute instance", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set session current compute instance", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *sessionStore) SetLatestCheckpointRun(
	ctx context.Context,
	sessionID string,
	checkpointRunID string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.Session{}).
		Where("id = ?", sessionID).
		Update("status", gorm.Expr(
			"jsonb_set(status, '{latestCheckpointRunId}', to_jsonb(?::text))",
			checkpointRunID,
		))
	if result.Error != nil {
		return translateDatabaseError("set session latest checkpoint run", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set session latest checkpoint run", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *sessionStore) SetRunnerSessionID(
	ctx context.Context,
	sessionID string,
	runnerSessionID string,
) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.Session{}).
		Where("id = ?", sessionID).
		Update("status", gorm.Expr(
			"jsonb_set(status, '{runnerSessionId}', to_jsonb(?::text))",
			runnerSessionID,
		))
	if result.Error != nil {
		return translateDatabaseError("record runner session ID", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("record runner session ID", gorm.ErrRecordNotFound)
	}
	return nil
}
