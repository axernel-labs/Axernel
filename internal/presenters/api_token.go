package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/auth/policy"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentAPIToken(token models.APIToken) api.APIToken {
	return api.APIToken{
		Id:                 token.ID,
		Name:               token.Name,
		DisplayPrefix:      token.DisplayPrefix,
		ProjectIds:         token.ScopedProjectIDs(),
		ProjectGrants:      permissionStrings(token.ProjectGrants),
		OrganisationGrants: permissionStrings(token.OrganisationGrants),
		CreatedAt:          token.CreatedAt,
		ExpiresAt:          token.ExpiresAt,
		RevokedAt:          token.RevokedAt,
	}
}

func PresentCreatedAPIToken(created services.CreatedAPIToken) api.CreatedAPIToken {
	return api.CreatedAPIToken{
		Token:  PresentAPIToken(*created.Token),
		Secret: created.Secret,
	}
}

func PresentAPITokenList(result *stores.PaginatedResult[models.APIToken]) api.APITokenList {
	items := make([]api.APIToken, 0, len(result.Items))
	for _, token := range result.Items {
		items = append(items, PresentAPIToken(token))
	}
	return api.APITokenList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func PresentAPITokenGrants(grants policy.TokenGrants) api.APITokenGrants {
	return api.APITokenGrants{
		ProjectGrants:      permissionStrings(grants.ProjectGrants),
		OrganisationGrants: permissionStrings(grants.OrganisationGrants),
	}
}

func permissionStrings(permissions []auth.Permission) []string {
	values := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		values = append(values, permission.String())
	}
	return values
}
