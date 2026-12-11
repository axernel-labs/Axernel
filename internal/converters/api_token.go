package converters

import (
	api "github.com/axernel-labs/axernel/apis/backend"
	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/services"
)

func ConvertCreateAPITokenRequest(request api.CreateAPITokenRequest) (services.CreateAPITokenInput, error) {
	projectGrants, err := parsePermissions(request.ProjectGrants)
	if err != nil {
		return services.CreateAPITokenInput{}, err
	}
	organisationGrants, err := parsePermissions(request.OrganisationGrants)
	if err != nil {
		return services.CreateAPITokenInput{}, err
	}
	return services.CreateAPITokenInput{
		Name:               request.Name,
		ExpiresAt:          request.ExpiresAt,
		ProjectIDs:         request.ProjectIds,
		ProjectGrants:      projectGrants,
		OrganisationGrants: organisationGrants,
	}, nil
}

func parsePermissions(values []string) ([]auth.Permission, error) {
	permissions := make([]auth.Permission, 0, len(values))
	for _, value := range values {
		permission, err := auth.ParsePermission(value)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, nil
}
