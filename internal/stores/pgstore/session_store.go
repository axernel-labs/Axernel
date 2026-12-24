package pgstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"

	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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
	filter stores.SessionListFilter,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Session], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.Session{}).
		Where("project_id = ?", projectID)

	if filter.Sort == stores.SessionSortNewest {
		query = query.Order("created_at DESC, id DESC")
	} else {
		query = query.Order("created_at ASC, id ASC")
	}

	query = applyResourceAccess(
		query,
		clause.Column{Table: sessionsTable, Name: resourceIDColumn},
		access,
	)

	if len(filter.Metadata) > 0 {
		encodedMetadata, err := json.Marshal(filter.Metadata)
		if err != nil {
			return nil, fmt.Errorf("encode session metadata filter: %w", err)
		}
		query = query.Where("metadata @> ?::jsonb", string(encodedMetadata))
	}

	if len(filter.States) > 0 {
		query = query.
			Joins(latestRunJoin).
			Where(sessionStateIsOneOf,
				sql.Named("closed", models.SessionStateClosed),
				sql.Named("idle", models.SessionStateIdle),
				sql.Named("running", models.SessionStateRunning),
				sql.Named("requires_action", models.SessionStateRequiresAction),
				sql.Named("states", filter.States),
			)
	}

	if filter.AgentID != "" {
		query = query.Where("sessions.agent_id = ?", filter.AgentID)
	}

	if filter.Search != "" {
		query = query.Where("sessions.name ILIKE ?", "%"+likePatternEscaper.Replace(filter.Search)+"%")
	}

	return paginate[models.Session](query, params)
}

var likePatternEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Keep in sync with sessionActivity in services/session_service.go, which computes the state shown to clients.
const sessionStateIsOneOf = `CASE
	WHEN sessions.closed_at IS NOT NULL THEN @closed
	WHEN latest_run.run_id IS NULL THEN @idle
	WHEN NOT latest_run.is_completed THEN @running
	WHEN latest_run.awaits_reply THEN @requires_action
	ELSE @idle
END IN @states`

var latestRunJoin = `LEFT JOIN LATERAL (
	SELECT
		runs.id AS run_id,
		` + runIsCompleted + ` AS is_completed,
		` + runAwaitsReply + ` AS awaits_reply
	FROM runs
	WHERE runs.session_id = sessions.id
	ORDER BY runs.created_at DESC, runs.id DESC
	LIMIT 1
) AS latest_run ON TRUE`

var (
	runIsCompleted = runConditionIsTrue(models.RunCompletedCondition)
	runAwaitsReply = runIsCompleted +
		" AND NOT " + runConditionIsTrue(models.RunFailedCondition) +
		" AND NOT " + runConditionIsTrue(models.RunCancelledCondition) +
		" AND runs.status->'submission'->'needsInput' IS NOT NULL"
)

func runConditionIsTrue(conditionType string) string {
	return fmt.Sprintf(
		`runs.status @> '{"conditions":[{"type":%q,"status":%q}]}'`,
		conditionType, metav1.ConditionTrue,
	)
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

func (s *sessionStore) UpdateCurrentComputeInstanceID(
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
		return translateDatabaseError("update session current compute instance", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update session current compute instance", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *sessionStore) UpdateClosedAt(ctx context.Context, sessionID string, closedAt time.Time) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.Session{}).
		Where("id = ?", sessionID).
		Update("closed_at", closedAt)
	if result.Error != nil {
		return translateDatabaseError("update session closed at", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update session closed at", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *sessionStore) UpdateLatestCheckpointRunID(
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
		return translateDatabaseError("update session latest checkpoint run", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update session latest checkpoint run", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *sessionStore) UpdateRunnerSessionID(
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

func (s *sessionStore) ClearRunnerSessionID(ctx context.Context, sessionID string) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.Session{}).
		Where("id = ?", sessionID).
		Update("status", gorm.Expr("status - 'runnerSessionId'"))
	if result.Error != nil {
		return translateDatabaseError("clear runner session ID", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("clear runner session ID", gorm.ErrRecordNotFound)
	}
	return nil
}
