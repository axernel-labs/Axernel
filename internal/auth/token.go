package auth

import (
	"fmt"
	"slices"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type TokenIdentity struct {
	ID                 string
	OrgID              string
	ProjectIDs         []string
	ProjectGrants      []TokenGrant
	OrganisationGrants []TokenGrant
}

type tokenGrantTarget string

const (
	tokenGrantAllIDs   tokenGrantTarget = "all_ids"
	tokenGrantSingleID tokenGrantTarget = "single_id"
)

type TokenGrant struct {
	permission Permission
	target     tokenGrantTarget
	resourceID string
}

func GrantAllIDs(permission Permission) TokenGrant {
	return TokenGrant{permission: permission, target: tokenGrantAllIDs}
}

func GrantResourceID(permission Permission, resourceID string) TokenGrant {
	return TokenGrant{permission: permission, target: tokenGrantSingleID, resourceID: resourceID}
}

func (token *TokenIdentity) isValid() bool {
	return token != nil && token.ID != "" && token.OrgID != ""
}

func (token *TokenIdentity) accessTo(scope Scope, organisationID string, permission Permission) (ResourceAccess, error) {
	if IsCredentialManagement(permission.Resource) {
		return ResourceAccess{}, apperrors.Forbidden("Credential management requires a browser session.")
	}
	if token.OrgID != organisationID {
		return ResourceAccess{}, apperrors.Forbidden(fmt.Sprintf(
			"Token %q does not have access to organisation %q.",
			token.ID, organisationID,
		))
	}

	if scope.Kind == ScopeProject {
		if !slices.Contains(token.ProjectIDs, scope.ID) {
			return ResourceAccess{}, apperrors.Forbidden(fmt.Sprintf(
				"Token %q is not scoped to project %q.", token.ID, scope.ID,
			))
		}
		return token.matchGrant(token.ProjectGrants, permission)
	}

	access, err := token.matchGrant(token.OrganisationGrants, permission)
	if err != nil {
		return ResourceAccess{}, err
	}
	if isProjectDiscovery(permission) {
		return access.restrictedTo(token.ProjectIDs), nil
	}
	return access, nil
}

func (token *TokenIdentity) matchGrant(grants []TokenGrant, permission Permission) (ResourceAccess, error) {
	var allowedResourceIDs []string
	for _, grant := range grants {
		if grant.permission != permission {
			continue
		}
		switch grant.target {
		case tokenGrantAllIDs:
			return ResourceAccess{All: true}, nil
		case tokenGrantSingleID:
			if permission.Action != actionCreate {
				allowedResourceIDs = append(allowedResourceIDs, grant.resourceID)
			}
		}
	}

	if len(allowedResourceIDs) == 0 {
		return ResourceAccess{}, apperrors.Forbidden(fmt.Sprintf(
			"Token %q does not grant permission %s.", token.ID, permission,
		))
	}

	slices.Sort(allowedResourceIDs)
	return ResourceAccess{IDs: slices.Compact(allowedResourceIDs)}, nil
}

func isProjectDiscovery(permission Permission) bool {
	return permission == ProjectList || permission == ProjectRead
}

func IsCredentialManagement(resource Resource) bool {
	switch resource {
	case ResourcePersonalTokens, ResourceAPITokens, ResourceServiceAccounts:
		return true
	default:
		return false
	}
}
