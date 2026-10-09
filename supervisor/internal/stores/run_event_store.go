package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// RunEventStore owns the runner events saved for each run.
type RunEventStore interface {
	ListAfter(ctx context.Context, runID string, afterID int64, limit int) ([]models.RunEventRow, error)
	AppendEvent(context.Context, models.RunnerEventRecord) error
	FirstSessionReadyEvent(ctx context.Context, runID string, runAttempt int) (*models.RunnerProgressEvent, error)
	FirstExecutionStartedEvent(ctx context.Context, runID string, runAttempt int) (*models.RunnerProgressEvent, error)
	ExecutionFinishedEvent(ctx context.Context, runID string, runAttempt int) (*models.RunnerExecutionFinishedEvent, error)
}
