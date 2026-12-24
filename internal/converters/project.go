package converters

import (
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

func ConvertCreateProjectRequest(organisationID string, request api.CreateProjectRequest) services.CreateProjectInput {
	return services.CreateProjectInput{
		OrganisationID:           organisationID,
		Name:                     request.Name,
		CheckpointRetentionCount: request.CheckpointRetentionCount,
	}
}

func ConvertUpdateProjectRequest(request api.UpdateProjectRequest) services.UpdateProjectInput {
	return services.UpdateProjectInput{
		Name:                     request.Name,
		CheckpointRetentionCount: request.CheckpointRetentionCount,
	}
}
