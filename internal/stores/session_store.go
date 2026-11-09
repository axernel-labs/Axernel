package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type SessionStore interface {
	SetRunnerSessionID(ctx context.Context, sessionID string, runnerSessionID string) error
	SetLatestCheckpointRun(ctx context.Context, sessionID string, checkpointRunID string) error
	Create(ctx context.Context, session *models.Session) (*models.Session, error)
	Get(ctx context.Context, sessionID string) (*models.Session, error)
	GetForUpdate(ctx context.Context, sessionID string) (*models.Session, error)
	SetCurrentComputeInstance(ctx context.Context, sessionID string, instanceID string) error
}
