package stores

import (
	"context"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"

	"github.com/axernel-labs/axernel/internal/models"
)

type SessionListFilter struct {
	Metadata map[string]string
	States   []models.SessionState
	AgentID  string
	Search   string
	Sort     SessionSort
}

type SessionSort string

const (
	SessionSortOldest SessionSort = "oldest"
	SessionSortNewest SessionSort = "newest"
)

type SessionStore interface {
	List(
		ctx context.Context,
		projectID string,
		filter SessionListFilter,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.Session], error)

	UpdateRunnerSessionID(ctx context.Context, sessionID string, runnerSessionID string) error
	ClearRunnerSessionID(ctx context.Context, sessionID string) error
	UpdateLatestCheckpointRunID(ctx context.Context, sessionID string, checkpointRunID string) error
	Create(ctx context.Context, session *models.Session) (*models.Session, error)
	Get(ctx context.Context, sessionID string) (*models.Session, error)
	GetForUpdate(ctx context.Context, sessionID string) (*models.Session, error)
	UpdateCurrentComputeInstanceID(ctx context.Context, sessionID string, instanceID string) error
	UpdateClosedAt(ctx context.Context, sessionID string, closedAt time.Time) error
}
