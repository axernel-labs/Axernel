package converters

import (
	api "github.com/axernel-labs/axernel/apis/backend"
	"github.com/axernel-labs/axernel/internal/models"
)

func ConvertCLILoginScope(scope api.CLILoginScope) (models.CLILoginScope, error) {
	projectGrants, err := parsePermissions(scope.ProjectGrants)
	if err != nil {
		return models.CLILoginScope{}, err
	}
	organisationGrants, err := parsePermissions(scope.OrganisationGrants)
	if err != nil {
		return models.CLILoginScope{}, err
	}
	return models.CLILoginScope{
		OrganisationID:     scope.OrganisationId,
		ProjectIDs:         scope.ProjectIds,
		ProjectGrants:      projectGrants,
		OrganisationGrants: organisationGrants,
	}, nil
}
