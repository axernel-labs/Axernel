package services

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type OrganisationService interface {
	Get(ctx context.Context, organisationID string) (*models.Organisation, error)
	InternalList(ctx context.Context, params stores.ListParams) (*stores.PaginatedResult[models.Organisation], error)
	ListCurrentUserOrganisations(
		ctx context.Context, params stores.ListParams,
	) (*stores.PaginatedResult[models.OrganisationMembership], error)
}

type OrganisationServiceSpec struct {
	Organisations           stores.OrganisationStore
	OrganisationMemberships stores.OrganisationMembershipStore
	PermissionService       auth.PermissionService
}

type organisationService struct {
	organisations           stores.OrganisationStore
	organisationMemberships stores.OrganisationMembershipStore
	permissions             auth.PermissionService
}

func NewOrganisationService(spec OrganisationServiceSpec) OrganisationService {
	return &organisationService{
		organisations:           spec.Organisations,
		organisationMemberships: spec.OrganisationMemberships,
		permissions:             spec.PermissionService,
	}
}

func (s *organisationService) Get(ctx context.Context, organisationID string) (*models.Organisation, error) {
	if err := s.permissions.Check(
		ctx, auth.OrganisationScope(organisationID), organisationID, auth.OrganisationRead,
	); err != nil {
		return nil, err
	}
	return s.organisations.Get(ctx, organisationID)
}

func (s *organisationService) InternalList(
	ctx context.Context, params stores.ListParams,
) (*stores.PaginatedResult[models.Organisation], error) {
	return s.organisations.List(ctx, params)
}

func (s *organisationService) ListCurrentUserOrganisations(
	ctx context.Context, params stores.ListParams,
) (*stores.PaginatedResult[models.OrganisationMembership], error) {
	identity, err := auth.RequireUser(ctx)
	if err != nil {
		return nil, err
	}
	filter := stores.UserMembershipFilter{
		UserID:         identity.Principal.ID,
		OrganisationID: identity.OrganisationID(),
	}
	return s.organisationMemberships.ListForUser(ctx, filter, params)
}
