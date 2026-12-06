package runworker

import (
	"context"
	"errors"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runoutcome"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
)

var errRunnerProtocol = errors.New("runner protocol failure")

type RunOperand struct {
	ID string
}

type RunService interface {
	Get(ctx context.Context, runID string) (models.Run, error)
	Credentials(runID string) (map[string]string, bool)
	RecordSessionID(ctx context.Context, runID, sessionID string) error
	RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	RecordCredentialsUnavailable(ctx context.Context, runID string) error
	AllocateRunAttempt(ctx context.Context, runID string) (models.Run, error)
	RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	RecordCheckpointNotReady(ctx context.Context, runID string, runAttempt int, reason, message string) error
	RecordCheckpointReady(ctx context.Context, runID string, runAttempt int, checkpoint models.RunCheckpoint) error
	RecordExecutionCompleted(ctx context.Context, runID string, runAttempt int) error
	RecordProcessingCompleted(ctx context.Context, runID string, runAttempt int) error
	// RecordCompletedWithFailure adds Failed and Completed with the failure details.
	RecordCompletedWithFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	RecordCompletedWithCancellation(ctx context.Context, runID string, runAttempt int) error
	RecordCompletedWithInterruption(ctx context.Context, runID string, runAttempt int, reason string) error
}

type RunExecution interface {
	Inspect(ctx context.Context, runID string, runAttempt int) (runnerprocess.State, error)
	Start(ctx context.Context, run models.Run, credentials map[string]string, session strandsrequest.Session) error
	Stop(ctx context.Context, runID string) error
}

type RunOutcomeEvaluator interface {
	Evaluate(ctx context.Context, run models.Run, observation runnerprocess.ProcessObservation) (runoutcome.Decision, error)
}

type RunCheckpointer interface {
	Capture(ctx context.Context, runID string) (models.RunCheckpoint, error)
}
