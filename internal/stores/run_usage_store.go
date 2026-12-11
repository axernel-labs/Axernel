package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ProjectUsageFilter struct {
	From    *time.Time
	To      *time.Time
	AgentID string
}

type RunUsageStore interface {
	SummarizeForProject(ctx context.Context, projectID string, filter ProjectUsageFilter) (*models.ProjectUsageTotals, error)
	SummarizeForProjectByDay(ctx context.Context, projectID string, filter ProjectUsageFilter) ([]models.ProjectUsageDay, error)
	SummarizeForProjectByAgent(
		ctx context.Context,
		projectID string,
		filter ProjectUsageFilter,
	) ([]models.ProjectUsageAgent, error)
	TopSessionsByUsage(ctx context.Context, projectID string, filter ProjectUsageFilter) ([]models.ProjectUsageSession, error)
	Ensure(ctx context.Context, usage *models.RunUsage) error
	Get(ctx context.Context, runID string) (*models.RunUsage, error)
	List(ctx context.Context, runIDs []string) ([]models.RunUsage, error)
	SummarizeForSession(ctx context.Context, sessionID string) (*models.SessionUsage, error)
	ListPendingRunIDsForCompletedRuns(ctx context.Context) ([]string, error)
	Record(ctx context.Context, runID string, measurement models.RunUsageMeasurement, recordedAt time.Time) error
}
