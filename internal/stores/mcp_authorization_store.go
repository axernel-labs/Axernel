package stores

import (
	"context"
	"time"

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

	UpdateRevisionAndStatus(ctx context.Context, authorization *models.MCPAuthorization) error

	UpdateStatusForRevision(
		ctx context.Context,
		authorizationID string,
		revision int64,
		status models.MCPAuthorizationStatus,
	) (bool, error)

	UpdateDeletionTimestamp(ctx context.Context, authorizationID string, requestedAt time.Time) error

	SoftDelete(ctx context.Context, authorizationID string, deletedAt time.Time) error

	ClearCredentialSecret(ctx context.Context, authorizationID string) error

	List(
		ctx context.Context,
		projectID string,
		connectionID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.MCPAuthorization], error)
}
