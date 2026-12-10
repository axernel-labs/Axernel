package auth

import (
	"context"
	"fmt"
	"slices"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type PermissionService interface {
	Check(ctx context.Context, scope Scope, resourceID string, permission Permission) error
	ListAccess(ctx context.Context, scope Scope, resource Resource) (ResourceAccess, error)
	RoleAllowsForPrincipal(ctx context.Context, principal Principal, scope Scope, permission Permission) (bool, error)
	RequireSystemAccess(ctx context.Context) error
}

type ResourceAccess struct {
	All bool
	IDs []string
}

func (access ResourceAccess) includes(resourceID string) bool {
	return access.All || (resourceID != "" && slices.Contains(access.IDs, resourceID))
}

func (access ResourceAccess) restrictedTo(resourceIDs []string) ResourceAccess {
	allowed := make([]string, 0, len(resourceIDs))
	for _, resourceID := range resourceIDs {
		if access.includes(resourceID) {
			allowed = append(allowed, resourceID)
		}
	}
	slices.Sort(allowed)
	return ResourceAccess{IDs: slices.Compact(allowed)}
}

type PolicyEvaluator interface {
	PrincipalHasPermission(principal Principal, scope Scope, permission Permission) (bool, error)
	PrincipalHasRole(principal Principal, scope Scope, role RoleID) (bool, error)
	RoleHasPermission(role RoleID, permission Permission) (bool, error)
}

type OrganisationResolver interface {
	OrganisationID(ctx context.Context, projectID string) (string, error)
}

type PermissionServiceSpec struct {
	Policies             PolicyEvaluator
	OrganisationResolver OrganisationResolver
}

type permissionService struct {
	policies             PolicyEvaluator
	organisationResolver OrganisationResolver
}

func NewPermissionService(spec PermissionServiceSpec) PermissionService {
	return &permissionService{
		policies:             spec.Policies,
		organisationResolver: spec.OrganisationResolver,
	}
}

func (s *permissionService) Check(ctx context.Context, scope Scope, resourceID string, permission Permission) error {
	access, err := s.resolveAccess(ctx, scope, permission)
	if err != nil {
		return err
	}
	if !access.includes(resourceID) {
		return apperrors.Forbidden(fmt.Sprintf("Permission %s is not granted for ID %q.", permission, resourceID))
	}
	return nil
}

func (s *permissionService) ListAccess(ctx context.Context, scope Scope, resource Resource) (ResourceAccess, error) {
	return s.resolveAccess(ctx, scope, Permission{Resource: resource, Action: actionList})
}

func (s *permissionService) RoleAllowsForPrincipal(
	ctx context.Context, principal Principal, scope Scope, permission Permission,
) (bool, error) {
	if !principal.isValid() {
		return false, apperrors.Unauthenticated("Invalid principal.")
	}
	organisationID, err := s.organisationIDForScope(ctx, scope)
	if err != nil {
		return false, err
	}
	return s.roleAllows(principal, scope, organisationID, permission)
}

func (s *permissionService) RequireSystemAccess(ctx context.Context) error {
	identity, err := RequireIdentity(ctx)
	if err != nil {
		return err
	}
	if identity.AuthMethod != AuthMethodSystem {
		return apperrors.Forbidden("Platform management requires system access.")
	}
	return nil
}

func (s *permissionService) resolveAccess(ctx context.Context, scope Scope, permission Permission) (ResourceAccess, error) {
	identity, err := RequireIdentity(ctx)
	if err != nil {
		return ResourceAccess{}, err
	}
	if identity.AuthMethod == AuthMethodSystem {
		return ResourceAccess{All: true}, nil
	}

	organisationID, err := s.organisationIDForScope(ctx, scope)
	if err != nil {
		return ResourceAccess{}, err
	}
	if err := s.requireRolePermission(identity.Principal, scope, organisationID, permission); err != nil {
		return ResourceAccess{}, err
	}

	if identity.AuthMethod == AuthMethodAPIToken {
		return identity.Token.accessTo(scope, organisationID, permission)
	}
	return ResourceAccess{All: true}, nil
}

func (s *permissionService) organisationIDForScope(ctx context.Context, scope Scope) (string, error) {
	if scope.ID == "" {
		return "", apperrors.InvalidRequest("Scope ID is required.")
	}
	switch scope.Kind {
	case ScopeOrganisation:
		return scope.ID, nil
	case ScopeProject:
		return s.organisationResolver.OrganisationID(ctx, scope.ID)
	default:
		return "", apperrors.InvalidRequest("Unsupported authorization scope.")
	}
}

func (s *permissionService) requireRolePermission(
	principal Principal, scope Scope, organisationID string, permission Permission,
) error {
	granted, err := s.roleAllows(principal, scope, organisationID, permission)
	if err != nil {
		return err
	}
	if !granted {
		return apperrors.Forbidden(fmt.Sprintf(
			"Principal %q lacks permission %s in %s %q.",
			principal.ID, permission, scope.Kind, scope.ID,
		))
	}
	return nil
}

func (s *permissionService) roleAllows(
	principal Principal, scope Scope, organisationID string, permission Permission,
) (bool, error) {
	granted, err := s.policies.PrincipalHasPermission(principal, scope, permission)
	if err != nil {
		return false, apperrors.Internal("Unable to check permissions.", err)
	}
	if !granted && scope.Kind == ScopeProject {
		return s.grantedByOrganisationAdmin(principal, organisationID, permission)
	}
	return granted, nil
}

func (s *permissionService) grantedByOrganisationAdmin(
	principal Principal, organisationID string, permission Permission,
) (bool, error) {
	isAdmin, err := s.policies.PrincipalHasRole(principal, OrganisationScope(organisationID), OrganisationRoleAdmin.RoleID())
	if err != nil {
		return false, apperrors.Internal("Unable to check organisation administrator access.", err)
	}
	if !isAdmin {
		return false, nil
	}

	granted, err := s.policies.RoleHasPermission(ProjectRoleAdmin.RoleID(), permission)
	if err != nil {
		return false, apperrors.Internal("Unable to check inherited project administrator permissions.", err)
	}
	return granted, nil
}
