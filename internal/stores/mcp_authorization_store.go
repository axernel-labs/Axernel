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

	GetForUpdate(ctx context.Context, authorizationID string) (*models.MCPAuthorization, error)

	UpdateCredentialRevisionAndStatus(ctx context.Context, authorization *models.MCPAuthorization) error

	UpdateStatusForCredentialRevision(
		ctx context.Context,
		authorizationID string,
		credentialRevision int64,
		status models.MCPAuthorizationStatus,
	) (bool, error)

	List(
		ctx context.Context,
		projectID string,
		connectionID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.MCPAuthorization], error)
}
