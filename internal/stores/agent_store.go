package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type AgentStore interface {
	Create(ctx context.Context, agent *models.Agent) (*models.Agent, error)
	Get(ctx context.Context, id string) (*models.Agent, error)
	SetCurrentVersion(ctx context.Context, agentID, versionID string) error
}
