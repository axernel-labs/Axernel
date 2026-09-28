package stores

import (
	"context"
	"errors"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

var ErrNotFound = errors.New("run not found")
var ErrConflict = errors.New("run already has a different specification")
var ErrInvalidTransition = errors.New("run status transition is invalid")

type RunStore interface {
	Create(ctx context.Context, run models.Run) (models.Run, bool, error)
	Get(ctx context.Context, runID string) (models.Run, error)
	ListActiveIDs(ctx context.Context) ([]string, error)
	RecordSessionReady(ctx context.Context, runID, sessionID string) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	MarkAwaitingCredentials(ctx context.Context, runID string) error
	ClearAwaitingCredentials(ctx context.Context, runID string) error
	RecordRunnerLaunched(ctx context.Context, runID string) error
}
