package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type MCPConnectionStore interface {
	Create(
		ctx context.Context,
		connection *models.MCPConnection,
	) (*models.MCPConnection, error)

	Get(
		ctx context.Context,
		connectionID string,
	) (*models.MCPConnection, error)

	GetByName(ctx context.Context, organisationID string, name string) (*models.MCPConnection, error)

	List(
		ctx context.Context,
		orgID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.MCPConnection], error)
}
