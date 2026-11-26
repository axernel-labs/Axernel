package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateEnvironmentRequest(request api.CreateEnvironmentRequest) services.CreateEnvironmentInput {
	return services.CreateEnvironmentInput{
		Name:        request.Name,
		Description: request.GetDescription(),
		Spec:        convertEnvironmentSpec(request.Spec),
	}
}

func ConvertUpdateEnvironmentRequest(request api.UpdateEnvironmentRequest) services.UpdateEnvironmentInput {
	return services.UpdateEnvironmentInput{
		BaseVersion: int(request.BaseVersion),
		Name:        request.Name,
		Description: request.Description,
		Spec:        convertEnvironmentSpec(request.Spec),
	}
}

func convertEnvironmentSpec(spec api.EnvironmentSpec) models.EnvironmentSpec {
	tools := make([]models.EnvironmentTool, 0, len(spec.Tools))
	for _, tool := range spec.Tools {
		tools = append(tools, models.EnvironmentTool{
			Name:        tool.Name,
			Description: tool.Description,
		})
	}

	return models.EnvironmentSpec{
		Image: spec.Image,
		Resources: models.ComputeResources{
			CPU:       spec.Resources.Cpu,
			MemoryMiB: spec.Resources.MemoryMiB,
		},
		Variables: spec.GetVariables(),
		Tools:     tools,
	}
}
