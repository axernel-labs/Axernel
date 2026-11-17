package converters

import (
	"encoding/json"
	"fmt"
	"slices"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateAgentRequest(request api.CreateAgentRequest) (services.CreateAgentInput, error) {
	spec, err := agentSpec(request.Spec)
	if err != nil {
		return services.CreateAgentInput{}, err
	}

	return services.CreateAgentInput{
		Name:                 request.Name,
		Description:          request.GetDescription(),
		ConfiguredModelID:    request.ConfiguredModelId,
		EnvironmentVersionID: request.EnvironmentVersionId,
		Spec:                 spec,
		MCPConnections:       agentMCPConnectionInputs(request.McpConnections),
		SkillBundles:         agentSkillBundleInputs(request.SkillBundles),
	}, nil
}

func agentSpec(spec api.AgentSpec) (models.AgentSpec, error) {
	outputSchema, err := json.Marshal(spec.OutputSchema)
	if err != nil {
		return models.AgentSpec{}, fmt.Errorf("encode agent output schema: %w", err)
	}

	var inputSchema json.RawMessage
	if spec.InputSchema != nil {
		inputSchema, err = json.Marshal(spec.InputSchema)
		if err != nil {
			return models.AgentSpec{}, fmt.Errorf("encode agent input schema: %w", err)
		}
	}

	settings := models.AgentModelSettings{}
	if spec.ModelSettings != nil {
		settings.MaxOutputTokens = spec.ModelSettings.MaxOutputTokens
	}

	return models.AgentSpec{
		Instructions:  spec.Instructions,
		InputSchema:   inputSchema,
		OutputSchema:  outputSchema,
		ModelSettings: settings,
		Artifacts:     agentArtifacts(spec.Artifacts),
		Limits: models.AgentLimits{
			MaxSteps:       spec.Limits.MaxSteps,
			TimeoutMinutes: spec.Limits.TimeoutMinutes,
		},
	}, nil
}

func agentArtifacts(requirements []api.AgentArtifactRequirement) []models.AgentArtifactRequirement {
	artifacts := make([]models.AgentArtifactRequirement, 0, len(requirements))
	for _, requirement := range requirements {
		artifacts = append(artifacts, models.AgentArtifactRequirement{
			Name:      requirement.Name,
			FileName:  requirement.FileName,
			Required:  requirement.Required,
			MediaType: requirement.GetMediaType(),
		})
	}
	return artifacts
}

func agentMCPConnectionInputs(selections []api.AgentMCPConnectionInput) []services.AgentMCPConnectionInput {
	connections := make([]services.AgentMCPConnectionInput, 0, len(selections))
	for _, selection := range selections {
		connections = append(connections, services.AgentMCPConnectionInput{
			ConnectionName: selection.ConnectionName,
			AllowedTools:   slices.Clone(selection.AllowedTools),
		})
	}
	return connections
}

func agentSkillBundleInputs(selections []api.AgentSkillBundleInput) []services.AgentSkillBundleInput {
	bundles := make([]services.AgentSkillBundleInput, 0, len(selections))
	for _, selection := range selections {
		bundles = append(bundles, services.AgentSkillBundleInput{
			Name:    selection.Name,
			Version: selection.Version,
		})
	}
	return bundles
}
