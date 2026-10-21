package auth

import (
	"context"
	"fmt"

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
	identity, err := requireIdentity(ctx)
	if err != nil {
		return err
	}

	switch identity.AuthMethod {
	case AuthMethodSystem:
		return nil
	case AuthMethodAPIToken:
		return apperrors.Forbidden("API-token authorization is not available yet.")
	}

	if scope.ID == "" {
		return apperrors.InvalidRequest("Scope ID is required.")
	}

	subject := userSubject(identity.UserID)
	switch scope.Kind {
	case ScopeOrganisation:
		return s.checkDomainPermission(subject, organisationDomain(scope.ID), resource, action)
	case ScopeProject:
		return s.checkProjectPermission(ctx, subject, scope.ID, resource, action)
	default:
		return apperrors.InvalidRequest("Unsupported authorization scope.")
	}
}

func (s *permissionService) checkProjectPermission(
	ctx context.Context, subject, projectID string, resource Resource, action Action) error {
	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return err
	}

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
	if err := s.Check(ctx, scope, resource, "", ActionList); err != nil {
		return ResourceAccess{}, err
	}
	return ResourceAccess{All: true}, nil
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
