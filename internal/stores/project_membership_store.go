package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ProjectMembershipStore interface {
	Create(ctx context.Context, membership *models.ProjectMembership) error
	Get(ctx context.Context, projectID, userID string) (*models.ProjectMembership, error)
	GetForUpdate(ctx context.Context, projectID, userID string) (*models.ProjectMembership, error)
	UpdateRole(ctx context.Context, projectID, userID string, role auth.ProjectRole) error
	Delete(ctx context.Context, projectID, userID string) error
	ListForUserInOrganisation(ctx context.Context, organisationID, userID string) ([]models.ProjectMembership, error)
	List(
		ctx context.Context,
		projectID string,
		params ListParams,
	) (*PaginatedResult[models.ProjectMembership], error)
}
