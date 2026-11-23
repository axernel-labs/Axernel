package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type OrganisationMemberService interface {
	List(
		ctx context.Context, organisationID string, params stores.ListParams,
	) (*stores.PaginatedResult[models.OrganisationMembership], error)
	Add(
		ctx context.Context, organisationID, email string, role auth.OrganisationRole,
	) (*models.OrganisationMembership, error)
	ChangeRole(
		ctx context.Context, organisationID, userID string, role auth.OrganisationRole,
	) (*models.OrganisationMembership, error)
	Remove(ctx context.Context, organisationID, userID string) error
}

type OrganisationMemberServiceSpec struct {
	Users                   stores.UserStore
	OrganisationMemberships stores.OrganisationMembershipStore
	Memberships             MembershipWriter
	PermissionService       auth.PermissionService
}

type organisationMemberService struct {
	users                   stores.UserStore
	organisationMemberships stores.OrganisationMembershipStore
	memberships             MembershipWriter
	permissions             auth.PermissionService
}

func NewOrganisationMemberService(spec OrganisationMemberServiceSpec) OrganisationMemberService {
	return &organisationMemberService{
		users:                   spec.Users,
		organisationMemberships: spec.OrganisationMemberships,
		memberships:             spec.Memberships,
		permissions:             spec.PermissionService,
	}
}

func (s *organisationMemberService) List(
	ctx context.Context, organisationID string, params stores.ListParams,
) (*stores.PaginatedResult[models.OrganisationMembership], error) {
	err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), "", auth.OrganisationMembershipList)
	if err != nil {
		return nil, err
	}
	return s.organisationMemberships.List(ctx, organisationID, params)
}

func (s *organisationMemberService) Add(
	ctx context.Context, organisationID, email string, role auth.OrganisationRole,
) (*models.OrganisationMembership, error) {
	err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), "", auth.OrganisationMembershipCreate)
	if err != nil {
		return nil, err
	}
	user, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if apperrors.IsNotFound(err) {
		return nil, apperrors.NotFound("No registered user has this email.")
	}
	if err != nil {
		return nil, err
	}
	membership, err := s.memberships.AddOrganisationMember(ctx, organisationID, user.ID, role)
	if err != nil {
		return nil, err
	}
	membership.User = user
	return membership, nil
}

func (s *organisationMemberService) ChangeRole(
	ctx context.Context, organisationID, userID string, role auth.OrganisationRole,
) (*models.OrganisationMembership, error) {
	err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), userID, auth.OrganisationMembershipWrite)
	if err != nil {
		return nil, err
	}
	membership, err := s.memberships.ChangeOrganisationRole(ctx, organisationID, userID, role)
	if err != nil {
		return nil, err
	}
	if membership.User, err = s.users.Get(ctx, userID); err != nil {
		return nil, err
	}
	return membership, nil
}

func (s *organisationMemberService) Remove(ctx context.Context, organisationID, userID string) error {
	err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), userID, auth.OrganisationMembershipDelete)
	if err != nil {
		return err
	}
	return s.memberships.RemoveOrganisationMember(ctx, organisationID, userID)
}
