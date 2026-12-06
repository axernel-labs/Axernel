package pgstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const runsTable = "runs"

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

func (s *runStore) List(
	ctx context.Context,
	sessionID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Run], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.Run{}).
		Where("session_id = ?", sessionID).
		Order("created_at DESC, id DESC")
	query = applyResourceAccess(query, clause.Column{Table: runsTable, Name: resourceIDColumn}, access)
	return paginate[models.Run](query, params)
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

func (s *runStore) ListLatestForSessions(ctx context.Context, sessionIDs []string) ([]models.Run, error) {
	database := s.sessionFactory.New(ctx)

	var runs []models.Run
	err := database.
		Select("DISTINCT ON (session_id) *").
		Where("session_id IN ?", sessionIDs).
		Order("session_id, created_at DESC, id DESC").
		Find(&runs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list latest session runs", err)
	}

	return runs, nil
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

func (s *runStore) RecordComputeInstance(
	ctx context.Context,
	runID string,
	computeInstanceID string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.Run{}).
		Where("id = ?", runID).
		Update(
			"status",
			gorm.Expr(
				"jsonb_set(status, '{computeInstanceId}', to_jsonb(?::text))",
				computeInstanceID,
			),
		)
	if result.Error != nil {
		return translateDatabaseError(
			"record run compute instance",
			result.Error,
		)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError(
			"record run compute instance",
			gorm.ErrRecordNotFound,
		)
	}

	return nil
}

func (s *runStore) ListUnfinishedIDs(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	var runIDs []string
	err := database.Model(&models.Run{}).
		Where(`
			NOT EXISTS (
				SELECT 1
				FROM jsonb_array_elements(
					COALESCE(status->'conditions', '[]'::jsonb)
				) AS condition
				WHERE condition->>'type' = ?
					AND condition->>'status' = ?
			)
		`,
			models.RunCompletedCondition,
			metav1.ConditionTrue,
		).
		Order("id").
		Pluck("id", &runIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError("list unfinished runs", err)
	}

	return runIDs, nil
}

func (s *runStore) ListUnfinishedIDsForSession(
	ctx context.Context,
	sessionID string,
) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	var runIDs []string
	err := database.Model(&models.Run{}).
		Where("session_id = ?", sessionID).
		Where(`
			NOT EXISTS (
				SELECT 1
				FROM jsonb_array_elements(
					COALESCE(status->'conditions', '[]'::jsonb)
				) AS condition
				WHERE condition->>'type' = ?
					AND condition->>'status' = ?
			)
		`,
			models.RunCompletedCondition,
			metav1.ConditionTrue,
		).
		Order("id").
		Pluck("id", &runIDs).
		Error
	if err != nil {
		return nil, translateDatabaseError(
			"list unfinished session runs",
			err,
		)
	}

	return runIDs, nil
}

func (s *runStore) GetForUpdate(ctx context.Context, runID string) (*models.Run, error) {
	database := s.sessionFactory.New(ctx)

	var run models.Run
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Where("id = ?", runID).
		First(&run).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock run for update", err)
	}

	return &run, nil
}

func (s *runStore) UpdateStatus(ctx context.Context, runID string, status models.RunStatus) error {
	database := s.sessionFactory.New(ctx)

	encodedStatus, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("encode run status: %w", err)
	}

	result := database.Model(&models.Run{}).
		Where("id = ?", runID).
		Update("status", gorm.Expr("?::jsonb", string(encodedStatus)))
	if result.Error != nil {
		return translateDatabaseError("update run status", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update run status", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *runStore) HasExecutedRun(ctx context.Context, sessionID string) (bool, error) {
	database := s.sessionFactory.New(ctx)

	var exists bool
	err := database.Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM runs
			CROSS JOIN LATERAL jsonb_array_elements(
				COALESCE(runs.status->'conditions', '[]'::jsonb)
			) AS run_condition
			WHERE runs.session_id = ?
				AND run_condition->>'type' IN (?, ?)
				AND run_condition->>'status' = ?
		)
	`,
		sessionID,
		models.RunExecutionStartedCondition,
		models.RunExecutionCompletedCondition,
		metav1.ConditionTrue,
	).Scan(&exists).Error
	if err != nil {
		return false, translateDatabaseError("check session execution history", err)
	}

	return exists, nil
}

func (s *runStore) HasUnfinishedRunUsingMCPAuthorization(
	ctx context.Context,
	authorizationID string,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	var inUse bool
	err := database.Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM run_mcp_credentials AS credentials
			JOIN runs ON runs.id = credentials.run_id
			WHERE credentials.authorization_id = ?
				AND NOT (
					runs.status @> '{"conditions":[{"type":"Completed","status":"True"}]}'
				)
		)
	`, authorizationID).Scan(&inUse).Error
	if err != nil {
		return false, translateDatabaseError("check unfinished runs using MCP authorization", err)
	}

	return inUse, nil
}

var completedRunStatus = fmt.Sprintf(
	`{"conditions":[{"type":%q,"status":%q}]}`,
	models.RunCompletedCondition, metav1.ConditionTrue,
)

func (s *runStore) HasUnfinishedRunUsingModelProvider(
	ctx context.Context,
	providerID string,
) (bool, error) {
	database := s.sessionFactory.New(ctx)

	var runIDs []string
	err := database.
		Model(&models.Run{}).
		Joins("JOIN sessions ON sessions.id = runs.session_id").
		Joins("JOIN agent_versions ON agent_versions.id = sessions.agent_version_id").
		Joins("JOIN configured_models ON configured_models.id = agent_versions.configured_model_id").
		Where("configured_models.provider_id = ?", providerID).
		Where("NOT runs.status @> ?::jsonb", completedRunStatus).
		Limit(1).
		Pluck("runs.id", &runIDs).
		Error
	if err != nil {
		return false, translateDatabaseError("check unfinished runs using model provider", err)
	}

	return len(runIDs) > 0, nil
}

func (s *runStore) HasUnfinishedRunUsingConfiguredModel(ctx context.Context, modelID string) (bool, error) {
	database := s.sessionFactory.New(ctx)

	var runIDs []string
	err := database.
		Model(&models.Run{}).
		Joins("JOIN sessions ON sessions.id = runs.session_id").
		Joins("JOIN agent_versions ON agent_versions.id = sessions.agent_version_id").
		Where("agent_versions.configured_model_id = ?", modelID).
		Where("NOT runs.status @> ?::jsonb", completedRunStatus).
		Limit(1).
		Pluck("runs.id", &runIDs).
		Error
	if err != nil {
		return false, translateDatabaseError("check unfinished runs using configured model", err)
	}

	return len(runIDs) > 0, nil
}

func (s *runStore) UpdateCancellationRequestedAt(ctx context.Context, runID string, requestedAt time.Time) error {
	result := s.sessionFactory.New(ctx).Model(&models.Run{}).
		Where("id = ?", runID).
		Update("cancellation_requested_at", requestedAt)
	if result.Error != nil {
		return translateDatabaseError("update run cancellation request", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update run cancellation request", gorm.ErrRecordNotFound)
	}
	return nil
}
