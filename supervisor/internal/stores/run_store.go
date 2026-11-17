package stores

import (
	"context"
	"errors"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

var ErrCancellationRequested = errors.New("run cancellation requested")

var ErrNotFound = errors.New("run not found")
var ErrConflict = errors.New("run already has a different specification")

type RunStore interface {
	Ping(ctx context.Context) error
	Create(ctx context.Context, run models.Run) (models.Run, bool, error)
	Get(ctx context.Context, runID string) (models.Run, error)
	ListUnfinishedRunIDs(ctx context.Context) ([]string, error)
	RecordCancellationRequested(ctx context.Context, runID string, requestedAt time.Time) error
	RecordSessionID(ctx context.Context, runID, sessionID string) error
	RecordExecutionCompleted(ctx context.Context, runID string, runAttempt int) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	RecordCredentialsUnavailable(ctx context.Context, runID string) error
	RecordCredentialsAvailable(ctx context.Context, runID string) error
	IncrementSubmissionAttempts(ctx context.Context, runID string) error
	IncrementRunAttempt(ctx context.Context, runID string) error
	RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	UpdateStatus(ctx context.Context, runID string, update models.RunStatusUpdate) error
}
