package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type RunUsageStore interface {
	Ensure(ctx context.Context, usage *models.RunUsage) error
	Get(ctx context.Context, runID string) (*models.RunUsage, error)
	List(ctx context.Context, runIDs []string) ([]models.RunUsage, error)
	SummarizeForSession(ctx context.Context, sessionID string) (*models.SessionUsage, error)
	ListPendingRunIDsForCompletedRuns(ctx context.Context) ([]string, error)
	Record(ctx context.Context, runID string, measurement models.RunUsageMeasurement, recordedAt time.Time) error
}
