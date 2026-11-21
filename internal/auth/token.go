package auth

import (
	"fmt"
	"slices"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type TokenIdentity struct {
	ID     string
	OrgID  string
	Grants []TokenGrant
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

func (token *TokenIdentity) accessTo(organisationID string, permission Permission) (ResourceAccess, error) {
	if isCredentialManagement(permission.Resource) {
		return ResourceAccess{}, apperrors.Forbidden("Credential management requires a browser session.")
	}
	if token.OrgID != organisationID {
		return ResourceAccess{}, apperrors.Forbidden(fmt.Sprintf(
			"Token %q does not have access to organisation %q.",
			token.ID, organisationID,
		))
	}

	var allowedResourceIDs []string
	for _, grant := range token.Grants {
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

func isCredentialManagement(resource Resource) bool {
	switch resource {
	case ResourcePersonalTokens, ResourceAPITokens, ResourceServiceAccounts:
		return true
	default:
		return false
	}
}
