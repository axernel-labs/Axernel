package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type MCPAuthorizationStore interface {
	Create(
		ctx context.Context,
		authorization *models.MCPAuthorization,
	) (*models.MCPAuthorization, error)

	Get(
		ctx context.Context,
		authorizationID string,
	) (*models.MCPAuthorization, error)

	UpdateStatus(
		ctx context.Context,
		authorizationID string,
		status models.MCPAuthorizationStatus,
	) error

	List(
		ctx context.Context,
		projectID string,
		connectionID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.MCPAuthorization], error)
}
