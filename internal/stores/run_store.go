package stores

import (
	"context"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/models"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=run_store.go -destination=../mocks/mock_run_store.go -package=mocks
type RunStore interface {
	UpdateCancellationRequestedAt(ctx context.Context, runID string, requestedAt time.Time) error
	List(
		ctx context.Context,
		sessionID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.Run], error)

	// Also counts runs that ended by asking for input or saying they couldn't finish.
	HasEarlierSuccessfulRun(ctx context.Context, sessionID string, runID string) (bool, error)
	GetForUpdate(ctx context.Context, runID string) (*models.Run, error)
	UpdateStatus(ctx context.Context, runID string, status models.RunStatus) error
	ListUnfinishedIDs(ctx context.Context) ([]string, error)
	ListUnfinishedIDsForSession(ctx context.Context, sessionID string) ([]string, error)
	RecordComputeInstance(
		ctx context.Context,
		runID string,
		computeInstanceID string,
	) error
	Create(ctx context.Context, run *models.Run) (*models.Run, error)
	Get(ctx context.Context, runID string) (*models.Run, error)
	HasUnfinishedRun(ctx context.Context, sessionID string) (bool, error)
	ListLatestForSessions(ctx context.Context, sessionIDs []string) ([]models.Run, error)
	HasUnfinishedRunUsingMCPAuthorization(ctx context.Context, authorizationID string) (bool, error)
	HasUnfinishedRunUsingModelProvider(ctx context.Context, providerID string) (bool, error)
	HasUnfinishedRunUsingConfiguredModel(ctx context.Context, modelID string) (bool, error)
	GetByIdempotencyKey(
		ctx context.Context,
		sessionID string,
		idempotencyKey string,
	) (*models.Run, error)
}
