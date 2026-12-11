package pgstore

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RunUsageStoreSpec struct {
	SessionFactory db.SessionFactory
}

type runUsageStore struct {
	sessionFactory db.SessionFactory
}

func NewRunUsageStore(spec RunUsageStoreSpec) stores.RunUsageStore {
	return &runUsageStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *runUsageStore) Ensure(ctx context.Context, usage *models.RunUsage) error {
	database := s.sessionFactory.New(ctx)

	err := database.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "run_id"}},
		DoNothing: true,
	}).Create(usage).Error
	if err != nil {
		return translateDatabaseError("ensure run usage", err)
	}
	return nil
}

func (s *runUsageStore) List(ctx context.Context, runIDs []string) ([]models.RunUsage, error) {
	database := s.sessionFactory.New(ctx)

	var usages []models.RunUsage
	err := database.Where("run_id IN ?", runIDs).Find(&usages).Error
	if err != nil {
		return nil, translateDatabaseError("list run usages", err)
	}
	return usages, nil
}

func (s *runUsageStore) SummarizeForSession(ctx context.Context, sessionID string) (*models.SessionUsage, error) {
	database := s.sessionFactory.New(ctx)

	var usage models.SessionUsage
	err := database.
		Model(&models.RunUsage{}).
		Select(`
			count(*) FILTER (WHERE state = 'recorded') AS recorded_runs,
			count(*) FILTER (WHERE state = 'pending') AS pending_runs,
			count(*) FILTER (WHERE state = 'unavailable') AS unavailable_runs,
			coalesce(sum(input_tokens) FILTER (WHERE state = 'recorded'), 0) AS input_tokens,
			coalesce(sum(cache_read_input_tokens) FILTER (WHERE state = 'recorded'), 0) AS cache_read_input_tokens,
			coalesce(sum(cache_write_input_tokens) FILTER (WHERE state = 'recorded'), 0) AS cache_write_input_tokens,
			coalesce(sum(output_tokens) FILTER (WHERE state = 'recorded'), 0) AS output_tokens,
			coalesce(sum(reasoning_output_tokens) FILTER (WHERE state = 'recorded'), 0) AS reasoning_output_tokens,
			coalesce(sum(requests) FILTER (WHERE state = 'recorded'), 0) AS requests,
			coalesce(sum(failed_requests) FILTER (WHERE state = 'recorded'), 0) AS failed_requests,
			CASE WHEN count(*) FILTER (WHERE state = 'recorded' AND cost_usd IS NULL) > 0
				THEN NULL
				ELSE coalesce(sum(cost_usd) FILTER (WHERE state = 'recorded'), 0)
			END AS cost_usd`).
		Where("session_id = ?", sessionID).
		Scan(&usage).Error
	if err != nil {
		return nil, translateDatabaseError("summarize session usage", err)
	}
	return &usage, nil
}

const runUsageStartedAt = "coalesce((runs.status->>'executionStartedAt')::timestamptz, run_usages.created_at)"

func (s *runUsageStore) projectUsageQuery(
	ctx context.Context, projectID string, filter stores.ProjectUsageFilter,
) *gorm.DB {
	query := s.sessionFactory.New(ctx).
		Model(&models.RunUsage{}).
		Joins("JOIN runs ON runs.id = run_usages.run_id").
		Joins("JOIN sessions ON sessions.id = run_usages.session_id").
		Where("run_usages.project_id = ?", projectID)

	if filter.From != nil {
		query = query.Where(runUsageStartedAt+" >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where(runUsageStartedAt+" < ?", *filter.To)
	}
	if filter.AgentID != "" {
		query = query.Where("sessions.agent_id = ?", filter.AgentID)
	}

	return query
}

const projectUsageColumns = `
		count(DISTINCT run_usages.session_id) AS sessions,
		count(*) FILTER (WHERE run_usages.state = 'recorded') AS recorded_runs,
		count(*) FILTER (WHERE run_usages.state = 'pending') AS pending_runs,
		count(*) FILTER (WHERE run_usages.state = 'unavailable') AS unavailable_runs,
		count(*) FILTER (WHERE run_usages.state = 'recorded' AND cost_usd IS NULL) AS unpriced_runs,
		coalesce(sum(input_tokens) FILTER (WHERE run_usages.state = 'recorded'), 0) AS input_tokens,
		coalesce(sum(cache_read_input_tokens) FILTER (WHERE run_usages.state = 'recorded'), 0) AS cache_read_input_tokens,
		coalesce(sum(cache_write_input_tokens) FILTER (WHERE run_usages.state = 'recorded'), 0) AS cache_write_input_tokens,
		coalesce(sum(output_tokens) FILTER (WHERE run_usages.state = 'recorded'), 0) AS output_tokens,
		coalesce(sum(reasoning_output_tokens) FILTER (WHERE run_usages.state = 'recorded'), 0) AS reasoning_output_tokens,
		coalesce(sum(requests) FILTER (WHERE run_usages.state = 'recorded'), 0) AS requests,
		coalesce(sum(failed_requests) FILTER (WHERE run_usages.state = 'recorded'), 0) AS failed_requests,
		coalesce(sum(cost_usd) FILTER (WHERE run_usages.state = 'recorded'), 0) AS cost_usd
`

func (s *runUsageStore) SummarizeForProject(
	ctx context.Context, projectID string, filter stores.ProjectUsageFilter,
) (*models.ProjectUsageTotals, error) {
	var totals models.ProjectUsageTotals
	err := s.projectUsageQuery(ctx, projectID, filter).
		Select(projectUsageColumns).
		Scan(&totals).Error
	if err != nil {
		return nil, translateDatabaseError("summarize project usage", err)
	}
	return &totals, nil
}

func (s *runUsageStore) SummarizeForProjectByDay(
	ctx context.Context, projectID string, filter stores.ProjectUsageFilter,
) ([]models.ProjectUsageDay, error) {
	const day = "to_char(" + runUsageStartedAt + " AT TIME ZONE 'UTC', 'YYYY-MM-DD')"
	var days []models.ProjectUsageDay
	err := s.projectUsageQuery(ctx, projectID, filter).
		Select(day + " AS day, " + projectUsageColumns).
		Group("day").
		Order("day ASC").
		Scan(&days).Error
	if err != nil {
		return nil, translateDatabaseError("summarize project usage by day", err)
	}
	return days, nil
}

func (s *runUsageStore) SummarizeForProjectByAgent(
	ctx context.Context, projectID string, filter stores.ProjectUsageFilter,
) ([]models.ProjectUsageAgent, error) {
	byAgent := s.projectUsageQuery(ctx, projectID, filter).
		Select("sessions.agent_id, " + projectUsageColumns).
		Group("sessions.agent_id")

	var agents []models.ProjectUsageAgent
	err := s.sessionFactory.New(ctx).
		Table("(?) AS agent_usage", byAgent).
		Order("(input_tokens + output_tokens) DESC, agent_id ASC").
		Scan(&agents).Error
	if err != nil {
		return nil, translateDatabaseError("summarize project usage by agent", err)
	}
	return agents, nil
}

const projectUsageSessionLimit = 50

func (s *runUsageStore) TopSessionsByUsage(
	ctx context.Context, projectID string, filter stores.ProjectUsageFilter,
) ([]models.ProjectUsageSession, error) {
	usageBySession := s.projectUsageQuery(ctx, projectID, filter).
		Select(`
			sessions.id AS session_id,
			sessions.name,
			sessions.agent_id,
			sessions.created_at,
		` + projectUsageColumns).
		Group("sessions.id")

	var sessions []models.ProjectUsageSession
	err := s.sessionFactory.New(ctx).
		Table("(?) AS session_usage", usageBySession).
		Order("(input_tokens + output_tokens) DESC, session_id ASC").
		Limit(projectUsageSessionLimit).
		Scan(&sessions).Error
	if err != nil {
		return nil, translateDatabaseError("list top sessions by project usage", err)
	}
	return sessions, nil
}

func (s *runUsageStore) Get(ctx context.Context, runID string) (*models.RunUsage, error) {
	database := s.sessionFactory.New(ctx)

	var usage models.RunUsage
	if err := database.Where("run_id = ?", runID).First(&usage).Error; err != nil {
		return nil, translateDatabaseError("get run usage", err)
	}
	return &usage, nil
}

func (s *runUsageStore) ListPendingRunIDsForCompletedRuns(ctx context.Context) ([]string, error) {
	database := s.sessionFactory.New(ctx)

	var runIDs []string
	err := database.
		Model(&models.RunUsage{}).
		Joins("JOIN runs ON runs.id = run_usages.run_id").
		Where("run_usages.state = ?", models.RunUsageStatePending).
		Where("runs.status->>'completedAt' IS NOT NULL").
		Order("run_usages.run_id ASC").
		Pluck("run_usages.run_id", &runIDs).Error
	if err != nil {
		return nil, translateDatabaseError("list pending run usages", err)
	}
	return runIDs, nil
}

func (s *runUsageStore) Record(
	ctx context.Context,
	runID string,
	measurement models.RunUsageMeasurement,
	recordedAt time.Time,
) error {
	database := s.sessionFactory.New(ctx)

	err := database.
		Model(&models.RunUsage{}).
		Where("run_id = ? AND state = ?", runID, models.RunUsageStatePending).
		Updates(map[string]any{
			"state":                    models.RunUsageStateRecorded,
			"input_tokens":             measurement.InputTokens,
			"cache_read_input_tokens":  measurement.CacheReadInputTokens,
			"cache_write_input_tokens": measurement.CacheWriteInputTokens,
			"output_tokens":            measurement.OutputTokens,
			"reasoning_output_tokens":  measurement.ReasoningOutputTokens,
			"requests":                 measurement.Requests,
			"failed_requests":          measurement.FailedRequests,
			"cost_usd":                 measurement.CostUSD,
			"recorded_at":              recordedAt,
		}).Error
	if err != nil {
		return translateDatabaseError("record run usage", err)
	}
	return nil
}
