package auth

import (
	"fmt"
	"slices"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

const (
	allResourcePattern        = "*"
	allTokenActions    Action = "*"
)

func tokenResourceAccess(token *TokenIdentity, organisationID string, resource Resource, action Action) (ResourceAccess, error) {
	if err := validateTokenOrganisation(token, organisationID); err != nil {
		return ResourceAccess{}, err
	}

	var allowedResourceIDs []string
	allResourcesOfType := string(resource) + "/*"

	for _, grant := range token.Permissions {
		if !tokenActionsPermit(grant.Actions, action) {
			continue
		}

		switch grant.ResourcePattern {
		case allResourcePattern, allResourcesOfType:
			return ResourceAccess{All: true}, nil
		}

		if action == ActionCreate {
			continue
		}

		resourceID, matches := resourceIDFromPattern(grant.ResourcePattern, resource)
		if !matches {
			continue
		}
		allowedResourceIDs = append(allowedResourceIDs, resourceID)
	}

	if len(allowedResourceIDs) == 0 {
		return ResourceAccess{}, apperrors.Forbidden(fmt.Sprintf(
			"Token %q does not permit action %q on resource %q.",
			token.ID, action, resource,
		))
	}

	slices.Sort(allowedResourceIDs)
	return ResourceAccess{IDs: slices.Compact(allowedResourceIDs)}, nil
}

func validateTokenOrganisation(token *TokenIdentity, organisationID string) error {
	if token == nil || token.ID == "" || token.OrgID == "" {
		return apperrors.Unauthenticated("Invalid API-token identity.")
	}
	if token.OrgID != organisationID {
		return apperrors.Forbidden(fmt.Sprintf(
			"Token %q does not have access to organisation %q.",
			token.ID, organisationID,
		))
	}
	return nil
}

func tokenActionsPermit(actions []Action, requestedAction Action) bool {
	return slices.Contains(actions, requestedAction) || slices.Contains(actions, allTokenActions)
}

func resourceIDFromPattern(pattern string, requestedResource Resource) (string, bool) {
	resourceName, resourceID, hasSeparator := strings.Cut(pattern, "/")
	if !hasSeparator {
		return "", false
	}
	if resourceName != string(requestedResource) {
		return "", false
	}
	if resourceID == "" || strings.ContainsAny(resourceID, "/*") {
		return "", false
	}
	return resourceID, true
}
