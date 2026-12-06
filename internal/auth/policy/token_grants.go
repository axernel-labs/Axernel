package policy

import (
	"slices"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

type TokenGrants struct {
	ProjectGrants      []auth.Permission
	OrganisationGrants []auth.Permission
}

func GrantableToTokens() TokenGrants {
	return TokenGrants{
		ProjectGrants:      grantablePermissions(defaultProjectRoles()),
		OrganisationGrants: grantablePermissions(defaultOrganisationRoles()),
	}
}

func grantablePermissions(roles []RolePermissions) []auth.Permission {
	var grants []auth.Permission
	for _, role := range roles {
		for _, permission := range role.Permissions {
			if !auth.IsCredentialManagement(permission.Resource) && !slices.Contains(grants, permission) {
				grants = append(grants, permission)
			}
		}
	}
	slices.SortFunc(grants, func(a, b auth.Permission) int { return strings.Compare(a.String(), b.String()) })
	return grants
}
