package auth

import (
	"context"
	"fmt"
	"slices"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type OrganisationResolver interface {
	OrganisationID(ctx context.Context, projectID string) (string, error)
}

type PermissionServiceSpec struct {
	PolicyManager        PolicyManager
	OrganisationResolver OrganisationResolver
}

type permissionService struct {
	policies             PolicyManager
	organisationResolver OrganisationResolver
}

func NewPermissionService(spec PermissionServiceSpec) PermissionService {
	return &permissionService{
		policies:             spec.PolicyManager,
		organisationResolver: spec.OrganisationResolver,
	}
}

func (s *permissionService) Check(ctx context.Context, scope Scope, resource Resource, resourceID string, action Action) error {
	access, err := s.authorizedResourceAccess(ctx, scope, resource, action)
	if err != nil {
		return err
	}
	if access.All {
		return nil
	}
	if resourceID != "" && slices.Contains(access.IDs, resourceID) {
		return nil
	}
	return apperrors.Forbidden(fmt.Sprintf(
		"API token does not permit action %q on resource %q with ID %q.",
		action, resource, resourceID,
	))
}

func (s *permissionService) authorizedResourceAccess(
	ctx context.Context,
	scope Scope,
	resource Resource,
	action Action,
) (ResourceAccess, error) {
	identity, err := requireIdentity(ctx)
	if err != nil {
		return ResourceAccess{}, err
	}

	if identity.AuthMethod == AuthMethodSystem {
		return ResourceAccess{All: true}, nil
	}

	organisationID, err := s.scopeOrganisationID(ctx, scope)
	if err != nil {
		return ResourceAccess{}, err
	}

	var access ResourceAccess
	switch identity.AuthMethod {
	case AuthMethodSession:
		access = ResourceAccess{All: true}
	case AuthMethodAPIToken:
		access, err = tokenResourceAccess(identity.Token, organisationID, resource, action)
		if err != nil {
			return ResourceAccess{}, err
		}
	default:
		return ResourceAccess{}, apperrors.InvalidRequest("Unsupported authorization method.")
	}

	subject := userSubject(identity.UserID)
	switch scope.Kind {
	case ScopeOrganisation:
		err = s.checkDomainPermission(subject, organisationDomain(scope.ID), resource, action)
	case ScopeProject:
		err = s.checkProjectPermission(subject, scope.ID, organisationID, resource, action)
	}
	if err != nil {
		return ResourceAccess{}, err
	}
	return access, nil
}

func (s *permissionService) scopeOrganisationID(ctx context.Context, scope Scope) (string, error) {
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

func (s *permissionService) checkProjectPermission(
	subject, projectID, organisationID string, resource Resource, action Action) error {
	isOrganisationAdmin, err := s.policies.HasRole(subject, organisationDomain(organisationID), casbinOrganisationAdmin)
	if err != nil {
		return apperrors.Internal("Unable to check organisation administrator access.", err)
	}
	if isOrganisationAdmin {
		return nil
	}
	return s.checkDomainPermission(subject, projectDomain(projectID), resource, action)
}

func (s *permissionService) checkDomainPermission(subject, domain string, resource Resource, action Action) error {
	allowed, err := s.policies.CheckPermission(subject, domain, resource, action)
	if err != nil {
		return apperrors.Internal("Unable to check permissions.", err)
	}
	if !allowed {
		return apperrors.Forbidden(fmt.Sprintf(
			"Subject %q does not have permission to %q resource %q in %q.",
			subject, action, resource, domain,
		))
	}
	return nil
}

func (s *permissionService) ListAccess(ctx context.Context, scope Scope, resource Resource) (ResourceAccess, error) {
	return s.authorizedResourceAccess(ctx, scope, resource, ActionList)
}

func (s *permissionService) CheckPlatformResourceAccess(ctx context.Context, resource Resource, action Action) error {
	identity, err := requireIdentity(ctx)
	if err != nil {
		return err
	}
	if identity.AuthMethod != AuthMethodSystem {
		return apperrors.Forbidden("Platform management requires system access.")
	}
	return nil
}

func requireIdentity(ctx context.Context) (Identity, error) {
	identity, found := IdentityFromContext(ctx)
	if !found {
		return Identity{}, apperrors.Unauthenticated("Authentication is required.")
	}

	switch identity.AuthMethod {
	case AuthMethodSystem:
		return identity, nil
	case AuthMethodSession, AuthMethodAPIToken:
		if identity.UserID != "" {
			return identity, nil
		}
	}
	return Identity{}, apperrors.Unauthenticated("Invalid identity.")
}

func userSubject(userID string) string {
	return "user:" + userID
}

func organisationDomain(organisationID string) string {
	return "organisation:" + organisationID
}

func projectDomain(projectID string) string {
	return "project:" + projectID
}
