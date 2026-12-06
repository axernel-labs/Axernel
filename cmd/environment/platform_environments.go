package environment

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/config"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func (e *environmentImpl) seedPlatformEnvironments(ctx context.Context) error {
	if e.Config.PlatformEnvironmentsFile == nil {
		return nil
	}

	configuration, err := config.LoadPlatformEnvironments(*e.Config.PlatformEnvironmentsFile)
	if err != nil {
		return err
	}

	for _, definition := range configuration.Environments {
		input := platformEnvironmentInput(definition)
		if _, err := e.Services.EnvironmentService.UpsertForPlatform(ctx, input); err != nil {
			return fmt.Errorf("seed platform environment %q: %w", definition.Name, err)
		}
	}

	return nil
}

func platformEnvironmentInput(definition config.PlatformEnvironmentConfig) services.CreateEnvironmentInput {
	tools := make([]models.EnvironmentTool, 0, len(definition.Spec.Tools))
	for _, tool := range definition.Spec.Tools {
		tools = append(tools, models.EnvironmentTool{
			Name:        tool.Name,
			Description: tool.Description,
		})
	}

	return services.CreateEnvironmentInput{
		Name:        definition.Name,
		Description: definition.Description,
		Spec: models.EnvironmentSpec{
			Image: definition.Spec.Image,
			Resources: models.ComputeResources{
				CPU:       definition.Spec.Resources.CPU,
				MemoryMiB: definition.Spec.Resources.MemoryMiB,
			},
			Variables: definition.Spec.Variables,
			Tools:     tools,
		},
	}
}
