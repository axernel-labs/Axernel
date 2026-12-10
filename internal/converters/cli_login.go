package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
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
