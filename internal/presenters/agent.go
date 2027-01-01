package presenters

import (
	"encoding/json"
	"fmt"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

func PresentAgent(agent models.Agent) (api.Agent, error) {
	if agent.CurrentVersion == nil {
		return api.Agent{}, fmt.Errorf("agent %s has no loaded current version", agent.ID)
	}

	version, err := PresentAgentVersion(*agent.CurrentVersion)
	if err != nil {
		return api.Agent{}, err
	}

	return api.Agent{
		Id:             agent.ID,
		ProjectId:      agent.ProjectID,
		Name:           agent.Name,
		Description:    agent.Description,
		CurrentVersion: version,
		CreatedAt:      agent.CreatedAt,
		UpdatedAt:      agent.UpdatedAt,
	}, nil
}

func PresentAgentList(result *stores.PaginatedResult[models.Agent]) (api.AgentList, error) {
	items := make([]api.Agent, 0, len(result.Items))
	for _, agent := range result.Items {
		item, err := PresentAgent(agent)
		if err != nil {
			return api.AgentList{}, err
		}
		items = append(items, item)
	}

	return api.AgentList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}, nil
}

func PresentAgentVersionList(
	result *stores.PaginatedResult[models.AgentVersion],
) (api.AgentVersionList, error) {
	items := make([]api.AgentVersion, 0, len(result.Items))
	for _, version := range result.Items {
		item, err := PresentAgentVersion(version)
		if err != nil {
			return api.AgentVersionList{}, err
		}
		items = append(items, item)
	}

	return api.AgentVersionList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}, nil
}

func PresentAgentVersion(version models.AgentVersion) (api.AgentVersion, error) {
	spec, err := presentAgentSpec(version.Spec)
	if err != nil {
		return api.AgentVersion{}, err
	}

	return api.AgentVersion{
		Id:                   version.ID,
		Version:              int32(version.Version),
		ConfiguredModelId:    version.ConfiguredModelID,
		EnvironmentVersionId: version.EnvironmentVersionID,
		Spec:                 spec,
		CreatedAt:            version.CreatedAt,
	}, nil
}

func presentAgentSpec(spec models.AgentSpec) (api.AgentSpec, error) {
	var outputSchema map[string]any
	if err := json.Unmarshal(spec.OutputSchema, &outputSchema); err != nil {
		return api.AgentSpec{}, fmt.Errorf("decode agent output schema: %w", err)
	}

	var inputSchema map[string]any
	if len(spec.InputSchema) > 0 {
		if err := json.Unmarshal(spec.InputSchema, &inputSchema); err != nil {
			return api.AgentSpec{}, fmt.Errorf("decode agent input schema: %w", err)
		}
	}

	return api.AgentSpec{
		Harness:            api.AgentHarness(spec.Harness).Ptr(),
		BuiltinTools:       spec.BuiltinTools.Names(),
		Instructions:       spec.Instructions,
		InputSchema:        inputSchema,
		OutputSchema:       outputSchema,
		ModelSettings:      presentAgentModelSettings(spec.ModelSettings),
		Artifacts:          presentAgentArtifacts(spec.Artifacts),
		DynamicArtifacts:   presentDynamicArtifactPolicy(spec.DynamicArtifacts),
		McpConnections:     presentAgentMCPConnections(spec.MCPConnections),
		SkillBundles:       presentAgentSkillBundles(spec.SkillBundles),
		EnvironmentSecrets: presentEnvironmentSecrets(spec.EnvironmentSecrets),
		Limits: api.AgentLimits{
			MaxSteps:       spec.Limits.MaxSteps,
			TimeoutMinutes: spec.Limits.TimeoutMinutes,
		},
	}, nil
}

func presentAgentModelSettings(settings models.AgentModelSettings) *api.AgentModelSettings {
	if settings.MaxOutputTokens == nil {
		return nil
	}
	return &api.AgentModelSettings{MaxOutputTokens: settings.MaxOutputTokens}
}

func presentDynamicArtifactPolicy(policy *models.DynamicArtifactPolicy) *api.DynamicArtifactPolicy {
	if policy == nil {
		return nil
	}

	return &api.DynamicArtifactPolicy{
		MinFiles: api.PtrInt32(policy.MinFiles),
		MaxFiles: policy.MaxFiles,
	}
}

func presentAgentArtifacts(requirements []models.AgentArtifactRequirement) []api.AgentArtifactRequirement {
	artifacts := make([]api.AgentArtifactRequirement, 0, len(requirements))
	for _, requirement := range requirements {
		artifact := api.AgentArtifactRequirement{
			Name:     requirement.Name,
			FileName: requirement.FileName,
			Required: requirement.Required,
		}
		if requirement.MediaType != "" {
			artifact.MediaType = &requirement.MediaType
		}
		artifacts = append(artifacts, artifact)
	}
	return artifacts
}

func presentAgentMCPConnections(selections []models.AgentMCPConnection) []api.AgentMCPConnection {
	connections := make([]api.AgentMCPConnection, 0, len(selections))
	for _, selection := range selections {
		connections = append(connections, api.AgentMCPConnection{
			ConnectionName: selection.ConnectionName,
			AllowedTools:   selection.AllowedTools,
		})
	}
	return connections
}

func presentAgentSkillBundles(selections []models.AgentSkillBundle) []api.AgentSkillBundle {
	bundles := make([]api.AgentSkillBundle, 0, len(selections))
	for _, selection := range selections {
		bundles = append(bundles, api.AgentSkillBundle{
			Name:    selection.BundleName,
			Version: selection.Version,
		})
	}
	return bundles
}

func presentEnvironmentSecrets(secrets []models.EnvironmentSecret) []api.EnvironmentSecret {
	presented := make([]api.EnvironmentSecret, 0, len(secrets))
	for _, secret := range secrets {
		presented = append(presented, api.EnvironmentSecret{
			Variable: secret.Variable,
			SecretId: secret.SecretID,
			Version:  secret.Version,
			Key:      secret.Key,
		})
	}
	return presented
}
