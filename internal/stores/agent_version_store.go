package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type AgentVersionStore interface {
	Create(ctx context.Context, version *models.AgentVersion) (*models.AgentVersion, error)
	Get(ctx context.Context, id string) (*models.AgentVersion, error)
	GetForProject(ctx context.Context, projectID string, versionID string) (*models.AgentVersion, error)
	ListForAgent(
		ctx context.Context,
		agentID string,
		params ListParams,
	) (*PaginatedResult[models.AgentVersion], error)
}
