package converters

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

func ConvertCreateAgentRequest(request api.CreateAgentRequest) (services.CreateAgentInput, error) {
	spec := request.Spec
	convertedSpec, err := agentSpec(
		spec.GetHarness(),
		spec.BuiltinTools,
		spec.Instructions,
		spec.InputSchema,
		spec.OutputSchema,
		spec.ModelSettings,
		spec.Artifacts,
		spec.DynamicArtifacts,
		spec.Limits,
	)
	if err != nil {
		return services.CreateAgentInput{}, err
	}

	return services.CreateAgentInput{
		Name:        request.Name,
		Description: request.GetDescription(),
		Version: services.AgentVersionInput{
			ConfiguredModelID:    request.ConfiguredModelId,
			EnvironmentVersionID: request.EnvironmentVersionId,
			SkillBundles:         agentSkillBundleInputs(spec.SkillBundles),
			MCPConnections:       agentMCPConnectionInputs(spec.McpConnections),
			EnvironmentSecrets:   environmentSecretInputs(spec.EnvironmentSecrets),
			Spec:                 convertedSpec,
		},
	}, nil
}

func ConvertUpdateAgentRequest(request api.UpdateAgentRequest) (services.UpdateAgentInput, error) {
	spec := request.Spec
	convertedSpec, err := agentSpec(
		spec.GetHarness(),
		spec.BuiltinTools,
		spec.Instructions,
		spec.InputSchema,
		spec.OutputSchema,
		spec.ModelSettings,
		spec.Artifacts,
		spec.DynamicArtifacts,
		spec.Limits,
	)
	if err != nil {
		return services.UpdateAgentInput{}, err
	}

	return services.UpdateAgentInput{
		BaseVersion: int(request.BaseVersion),
		Name:        request.Name,
		Description: request.Description,
		Version: services.AgentVersionInput{
			ConfiguredModelID:    request.ConfiguredModelId,
			EnvironmentVersionID: request.EnvironmentVersionId,
			SkillBundles:         pinnedSkillBundleInputs(spec.SkillBundles),
			MCPConnections:       agentMCPConnectionInputs(spec.McpConnections),
			EnvironmentSecrets:   pinnedEnvironmentSecretInputs(spec.EnvironmentSecrets),
			Spec:                 convertedSpec,
		},
	}, nil
}

func agentSpec(
	harness api.AgentHarness,
	builtinTools []string,
	instructions string,
	inputSchema map[string]any,
	outputSchema map[string]any,
	modelSettings *api.AgentModelSettings,
	artifacts []api.AgentArtifactRequirement,
	dynamicArtifacts *api.DynamicArtifactPolicy,
	limits api.AgentLimits,
) (models.AgentSpec, error) {
	encodedOutputSchema, err := json.Marshal(outputSchema)
	if err != nil {
		return models.AgentSpec{}, fmt.Errorf("encode agent output schema: %w", err)
	}

	var encodedInputSchema json.RawMessage
	if inputSchema != nil {
		encodedInputSchema, err = json.Marshal(inputSchema)
		if err != nil {
			return models.AgentSpec{}, fmt.Errorf("encode agent input schema: %w", err)
		}
	}

	settings := models.AgentModelSettings{}
	if modelSettings != nil {
		settings.MaxOutputTokens = modelSettings.MaxOutputTokens
	}

	return models.AgentSpec{
		Harness:          models.AgentHarness(harness),
		BuiltinTools:     models.BuiltinToolsFromNames(builtinTools),
		Instructions:     instructions,
		InputSchema:      encodedInputSchema,
		OutputSchema:     encodedOutputSchema,
		ModelSettings:    settings,
		Artifacts:        agentArtifacts(artifacts),
		DynamicArtifacts: dynamicArtifactPolicy(dynamicArtifacts),
		Limits: models.AgentLimits{
			MaxSteps:       limits.MaxSteps,
			TimeoutMinutes: limits.TimeoutMinutes,
		},
	}, nil
}

func dynamicArtifactPolicy(policy *api.DynamicArtifactPolicy) *models.DynamicArtifactPolicy {
	if policy == nil {
		return nil
	}

	return &models.DynamicArtifactPolicy{
		MinFiles: policy.GetMinFiles(),
		MaxFiles: policy.MaxFiles,
	}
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

func agentMCPConnectionInputs(selections []api.AgentMCPConnection) []services.AgentMCPConnectionInput {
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

func pinnedSkillBundleInputs(bundles []api.AgentSkillBundle) []services.AgentSkillBundleInput {
	inputs := make([]services.AgentSkillBundleInput, 0, len(bundles))
	for _, bundle := range bundles {
		inputs = append(inputs, services.AgentSkillBundleInput{
			Name:    bundle.Name,
			Version: &bundle.Version,
		})
	}
	return inputs
}

func environmentSecretInputs(secrets []api.EnvironmentSecretInput) []services.EnvironmentSecretInput {
	inputs := make([]services.EnvironmentSecretInput, 0, len(secrets))
	for _, secret := range secrets {
		inputs = append(inputs, services.EnvironmentSecretInput{
			Variable: secret.Variable,
			SecretID: secret.SecretId,
			Version:  secret.Version,
			Key:      secret.Key,
		})
	}
	return inputs
}

func pinnedEnvironmentSecretInputs(secrets []api.EnvironmentSecret) []services.EnvironmentSecretInput {
	inputs := make([]services.EnvironmentSecretInput, 0, len(secrets))
	for _, secret := range secrets {
		inputs = append(inputs, services.EnvironmentSecretInput{
			Variable: secret.Variable,
			SecretID: secret.SecretId,
			Version:  &secret.Version,
			Key:      secret.Key,
		})
	}
	return inputs
}
