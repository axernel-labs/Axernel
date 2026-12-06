package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentEnvironment(environment models.Environment) api.Environment {
	return api.Environment{
		Id:             environment.ID,
		Owner:          presentEnvironmentOwner(environment),
		ProjectId:      environment.ProjectID,
		Name:           environment.Name,
		Description:    environment.Description,
		CurrentVersion: PresentEnvironmentVersion(*environment.CurrentVersion),
		CreatedAt:      environment.CreatedAt,
		UpdatedAt:      environment.UpdatedAt,
	}
}

func PresentEnvironmentList(result *stores.PaginatedResult[models.Environment]) api.EnvironmentList {
	items := make([]api.Environment, 0, len(result.Items))
	for _, environment := range result.Items {
		items = append(items, PresentEnvironment(environment))
	}

	return api.EnvironmentList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentEnvironmentOwner(environment models.Environment) api.EnvironmentOwner {
	if environment.IsPlatform() {
		return api.ENVIRONMENT_OWNER_PLATFORM
	}
	return api.ENVIRONMENT_OWNER_PROJECT
}

func PresentEnvironmentVersion(version models.EnvironmentVersion) api.EnvironmentVersion {
	return api.EnvironmentVersion{
		Id:        version.ID,
		Version:   int32(version.Version),
		Spec:      presentEnvironmentSpec(version.Spec),
		CreatedAt: version.CreatedAt,
	}
}

func PresentEnvironmentVersionList(
	result *stores.PaginatedResult[models.EnvironmentVersion],
) api.EnvironmentVersionList {
	items := make([]api.EnvironmentVersion, 0, len(result.Items))
	for _, version := range result.Items {
		items = append(items, PresentEnvironmentVersion(version))
	}

	return api.EnvironmentVersionList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentEnvironmentSpec(spec models.EnvironmentSpec) api.EnvironmentSpec {
	tools := make([]api.EnvironmentTool, 0, len(spec.Tools))
	for _, tool := range spec.Tools {
		tools = append(tools, api.EnvironmentTool{
			Name:        tool.Name,
			Description: tool.Description,
		})
	}

	var variables *map[string]string
	if len(spec.Variables) > 0 {
		variables = &spec.Variables
	}

	return api.EnvironmentSpec{
		Image: spec.Image,
		Resources: api.EnvironmentResources{
			Cpu:       spec.Resources.CPU,
			MemoryMiB: spec.Resources.MemoryMiB,
		},
		Variables: variables,
		Tools:     tools,
	}
}
