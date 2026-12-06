package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type AgentStore interface {
	Create(ctx context.Context, agent *models.Agent) (*models.Agent, error)
	Get(ctx context.Context, id string) (*models.Agent, error)
	GetForUpdate(ctx context.Context, id string) (*models.Agent, error)
	List(
		ctx context.Context,
		projectID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.Agent], error)
	UpdateNameAndDescription(ctx context.Context, agentID, name, description string) error
	SetCurrentVersion(ctx context.Context, agentID, versionID string) error
}
