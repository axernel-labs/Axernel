package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type ProjectMemberService interface {
	List(
		ctx context.Context, projectID string, params stores.ListParams,
	) (*stores.PaginatedResult[models.ProjectMembership], error)
	Add(ctx context.Context, projectID, email string, role auth.ProjectRole) (*models.ProjectMembership, error)
	ChangeRole(ctx context.Context, projectID, userID string, role auth.ProjectRole) (*models.ProjectMembership, error)
	Remove(ctx context.Context, projectID, userID string) error
}

type ProjectMemberServiceSpec struct {
	Users              stores.UserStore
	Projects           stores.ProjectStore
	ProjectMemberships stores.ProjectMembershipStore
	Memberships        MembershipWriter
	PermissionService  auth.PermissionService
}

type projectMemberService struct {
	users              stores.UserStore
	projects           stores.ProjectStore
	projectMemberships stores.ProjectMembershipStore
	memberships        MembershipWriter
	permissions        auth.PermissionService
}

func NewProjectMemberService(spec ProjectMemberServiceSpec) ProjectMemberService {
	return &projectMemberService{
		users:              spec.Users,
		projects:           spec.Projects,
		projectMemberships: spec.ProjectMemberships,
		memberships:        spec.Memberships,
		permissions:        spec.PermissionService,
	}
}

func (s *projectMemberService) List(
	ctx context.Context, projectID string, params stores.ListParams,
) (*stores.PaginatedResult[models.ProjectMembership], error) {
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), "", auth.ProjectMembershipList); err != nil {
		return nil, err
	}
	return s.projectMemberships.List(ctx, projectID, params)
}

func (s *projectMemberService) Add(
	ctx context.Context, projectID, email string, role auth.ProjectRole,
) (*models.ProjectMembership, error) {
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), "", auth.ProjectMembershipCreate); err != nil {
		return nil, err
	}
	project, err := s.projects.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	user, err := s.users.GetByEmailInOrganisation(ctx, project.OrgID, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, apperrors.WithNotFoundMessage(err, "No member of this organisation has that email.")
	}
	membership, err := s.memberships.AddProjectMember(ctx, project.OrgID, project.ID, user.ID, role)
	if err != nil {
		return nil, err
	}
	membership.User = user
	return membership, nil
}

func (s *projectMemberService) ChangeRole(
	ctx context.Context, projectID, userID string, role auth.ProjectRole,
) (*models.ProjectMembership, error) {
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), userID, auth.ProjectMembershipWrite); err != nil {
		return nil, err
	}
	membership, err := s.memberships.ChangeProjectRole(ctx, projectID, userID, role)
	if err != nil {
		return nil, err
	}
	if membership.User, err = s.users.Get(ctx, userID); err != nil {
		return nil, err
	}
	return membership, nil
}

func (s *projectMemberService) Remove(ctx context.Context, projectID, userID string) error {
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), userID, auth.ProjectMembershipDelete); err != nil {
		return err
	}
	return s.memberships.RemoveProjectMember(ctx, projectID, userID)
}
