package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type APITokenStore interface {
	Create(ctx context.Context, token *models.APIToken) error
	ListForOwner(
		ctx context.Context, organisationID, ownerUserID string, params ListParams,
	) (*PaginatedResult[models.APIToken], error)
	RevokeForOwner(ctx context.Context, organisationID, ownerUserID, tokenID string, revokedAt time.Time) error
	RevokeAllForOwner(ctx context.Context, organisationID, ownerUserID string, revokedAt time.Time) error
}
