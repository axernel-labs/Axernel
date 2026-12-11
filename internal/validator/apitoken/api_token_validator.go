package apitoken

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type APITokenValidatorSpec struct {
	OrganisationResolver auth.OrganisationResolver
	PermissionService    auth.PermissionService
}

type apiTokenValidator struct {
	organisationResolver auth.OrganisationResolver
	permissions          auth.PermissionService
}

func NewAPITokenValidator(spec APITokenValidatorSpec) validator.APITokenValidator {
	return &apiTokenValidator{
		organisationResolver: spec.OrganisationResolver,
		permissions:          spec.PermissionService,
	}
}

func (v *apiTokenValidator) Validate(ctx context.Context, token models.APIToken) error {
	if strings.TrimSpace(token.Name) == "" {
		return apperrors.InvalidRequest("Token name is required.")
	}
	if token.ExpiresAt != nil && !token.ExpiresAt.After(time.Now()) {
		return apperrors.InvalidRequest("Token expiry must be in the future.")
	}

	if token.OwnerUserID == "" {
		return apperrors.InvalidRequest("Token owner is required.")
	}

	owner := auth.Principal{Kind: auth.PrincipalKindUser, ID: token.OwnerUserID}
	selectedProjectScopes, err := v.requireSelectedProjects(ctx, owner, token)
	if err != nil {
		return err
	}
	if err := v.requireGrantsAllowedIn(ctx, owner, selectedProjectScopes, token.ProjectGrants); err != nil {
		return err
	}
	organisationScope := []auth.Scope{auth.OrganisationScope(token.OrgID)}
	return v.requireGrantsAllowedIn(ctx, owner, organisationScope, token.OrganisationGrants)
}

func (v *apiTokenValidator) requireSelectedProjects(
	ctx context.Context, owner auth.Principal, token models.APIToken,
) ([]auth.Scope, error) {
	scopes := make([]auth.Scope, 0, len(token.ProjectScopes))
	for _, projectID := range token.ScopedProjectIDs() {
		organisationID, err := v.organisationResolver.OrganisationID(ctx, projectID)
		if err != nil {
			return nil, err
		}
		if organisationID != token.OrgID {
			return nil, apperrors.NotFound("Project was not found.")
		}
		projectScope := auth.ProjectScope(projectID)
		hasRole, err := v.permissions.RoleAllowsForPrincipal(ctx, owner, projectScope, auth.ProjectRead)
		if err != nil {
			return nil, err
		}
		if !hasRole {
			return nil, apperrors.Forbidden("You have no role in the selected project.")
		}
		scopes = append(scopes, projectScope)
	}
	return scopes, nil
}

func (v *apiTokenValidator) requireGrantsAllowedIn(
	ctx context.Context, owner auth.Principal, scopes []auth.Scope, grants []auth.Permission,
) error {
	for _, grant := range grants {
		allowed, err := v.grantableInAnyScope(ctx, owner, grant, scopes)
		if err != nil {
			return err
		}
		if !allowed {
			return apperrors.InvalidRequest(fmt.Sprintf("%s cannot be granted to this token.", grant))
		}
	}
	return nil
}

func (v *apiTokenValidator) grantableInAnyScope(
	ctx context.Context, owner auth.Principal, grant auth.Permission, scopes []auth.Scope,
) (bool, error) {
	if auth.IsCredentialManagement(grant.Resource) {
		return false, nil
	}
	for _, scope := range scopes {
		allowed, err := v.permissions.RoleAllowsForPrincipal(ctx, owner, scope, grant)
		if err != nil || allowed {
			return allowed, err
		}
	}
	return false, nil
}
