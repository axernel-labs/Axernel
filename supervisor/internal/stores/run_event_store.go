package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// RunEventStore owns the runner events saved for each run.
type RunEventStore interface {
	AppendEvent(context.Context, models.RunnerEventRecord) error
	FirstSessionReadyEvent(context.Context, string) (*models.RunnerProgressEvent, error)
	FirstExecutionStartedEvent(context.Context, string) (*models.RunnerProgressEvent, error)
}
