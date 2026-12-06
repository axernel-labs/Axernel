package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type UserMembershipFilter struct {
	UserID         string
	OrganisationID string
}

type OrganisationMembershipStore interface {
	Create(ctx context.Context, membership *models.OrganisationMembership) error
	Get(ctx context.Context, organisationID, userID string) (*models.OrganisationMembership, error)
	UpdateRole(ctx context.Context, organisationID, userID string, role auth.OrganisationRole) error
	Delete(ctx context.Context, organisationID, userID string) error
	List(
		ctx context.Context,
		organisationID string,
		params ListParams,
	) (*PaginatedResult[models.OrganisationMembership], error)
	ListForUser(
		ctx context.Context, filter UserMembershipFilter, params ListParams,
	) (*PaginatedResult[models.OrganisationMembership], error)
	CountByRole(ctx context.Context, organisationID string, role auth.OrganisationRole) (int64, error)
}
