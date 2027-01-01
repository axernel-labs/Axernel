package axernel

import (
	"context"
	"slices"

	"github.com/axernel-labs/axernel/sdk/go/api"
)

type Harness string

const (
	HarnessPi      Harness = "pi"
	HarnessStrands Harness = "strands"
)

type BuiltinTool string

const (
	BuiltinToolRead        BuiltinTool = "read"
	BuiltinToolWrite       BuiltinTool = "write"
	BuiltinToolEdit        BuiltinTool = "edit"
	BuiltinToolShell       BuiltinTool = "shell"
	BuiltinToolUpdateTasks BuiltinTool = "update_tasks"
)

type AgentParams struct {
	Name        string
	Description string

	// Model is the name of a model. ModelID is used when it is empty.
	Model   string
	ModelID string
	// Environment is the name of an environment, at its current version. EnvironmentVersionID is used when it is empty.
	Environment          string
	EnvironmentVersionID string

	// Harness defaults to Pi on creation. Updates retain the current harness when empty.
	Harness      Harness
	BuiltinTools []BuiltinTool

	Instructions string
	// InputSchema is optional. Without it, a run accepts any input.
	InputSchema  Schema
	OutputSchema Schema
	// Artifacts are the files the agent should save.
	Artifacts        []AgentArtifact
	DynamicArtifacts *DynamicArtifactPolicy

	SkillBundles   []AgentSkillBundle
	MCPConnections []AgentMCPConnection
	Secrets        []AgentSecret

	MaxSteps       int
	TimeoutMinutes int
	// MaxOutputTokens uses the model's limit when zero.
	MaxOutputTokens int
}

type AgentArtifact struct {
	Name     string
	FileName string
	// Optional lets a run complete without this file.
	Optional  bool
	MediaType string
}

type DynamicArtifactPolicy struct {
	MinFiles int32
	MaxFiles int32
}

type AgentSkillBundle struct {
	Name string
	// Version uses the current one when zero. Update needs it set.
	Version int
}

type AgentMCPConnection struct {
	Name string
	// AllowedTools are exact tool names, or "*" for all of them.
	AllowedTools []string
}

// AgentSecret gives the agent's tools a project secret as an environment variable. The agent's code can read it.
type AgentSecret struct {
	Variable string
	SecretID string
	// Version uses the current one when zero. Update needs it set.
	Version int
	Key     string
}

func (p *Project) resolveNames(ctx context.Context, params AgentParams) (AgentParams, error) {
	if params.Model != "" {
		model, err := p.organisation.Models.Find(ctx, params.Model)
		if err != nil {
			return params, err
		}
		params.ModelID = model.ID
	}
	if params.Environment != "" {
		environment, err := p.Environments.Find(ctx, params.Environment)
		if err != nil {
			return params, err
		}
		params.EnvironmentVersionID = environment.CurrentVersion.ID
	}
	return params, nil
}

func (p AgentParams) copy() AgentParams {
	p.InputSchema = p.InputSchema.copy()
	p.OutputSchema = p.OutputSchema.copy()
	p.BuiltinTools = slices.Clone(p.BuiltinTools)
	p.Artifacts = slices.Clone(p.Artifacts)
	if p.DynamicArtifacts != nil {
		p.DynamicArtifacts = new(*p.DynamicArtifacts)
	}
	p.SkillBundles = slices.Clone(p.SkillBundles)
	p.MCPConnections = slices.Clone(p.MCPConnections)
	for i := range p.MCPConnections {
		p.MCPConnections[i].AllowedTools = slices.Clone(p.MCPConnections[i].AllowedTools)
	}
	p.Secrets = slices.Clone(p.Secrets)
	return p
}

func (p AgentParams) createRequest() api.CreateAgentRequest {
	spec := api.CreateAgentSpec{
		Harness:          p.harness(),
		BuiltinTools:     p.builtinTools(),
		Instructions:     p.Instructions,
		InputSchema:      p.InputSchema,
		OutputSchema:     p.OutputSchema,
		ModelSettings:    p.modelSettings(),
		Artifacts:        p.artifacts(),
		DynamicArtifacts: p.dynamicArtifacts(),
		McpConnections:   p.mcpConnections(),
		Limits:           p.limits(),
	}
	for _, bundle := range p.SkillBundles {
		spec.SkillBundles = append(spec.SkillBundles, api.AgentSkillBundleInput{
			Name: bundle.Name, Version: optionalNumber(bundle.Version),
		})
	}
	for _, secret := range p.Secrets {
		spec.EnvironmentSecrets = append(spec.EnvironmentSecrets, api.EnvironmentSecretInput{
			Variable: secret.Variable, SecretId: secret.SecretID, Version: optionalNumber(secret.Version), Key: secret.Key,
		})
	}
	return api.CreateAgentRequest{
		Name:                 p.Name,
		Description:          optional(p.Description),
		ConfiguredModelId:    p.ModelID,
		EnvironmentVersionId: p.EnvironmentVersionID,
		Spec:                 spec,
	}
}

func (p AgentParams) updateRequest(baseVersion int) api.UpdateAgentRequest {
	spec := api.AgentSpec{
		Harness:            p.harness(),
		BuiltinTools:       p.builtinTools(),
		Instructions:       p.Instructions,
		InputSchema:        p.InputSchema,
		OutputSchema:       p.OutputSchema,
		ModelSettings:      p.modelSettings(),
		Artifacts:          p.artifacts(),
		DynamicArtifacts:   p.dynamicArtifacts(),
		McpConnections:     p.mcpConnections(),
		SkillBundles:       []api.AgentSkillBundle{},
		EnvironmentSecrets: []api.EnvironmentSecret{},
		Limits:             p.limits(),
	}
	for _, bundle := range p.SkillBundles {
		spec.SkillBundles = append(spec.SkillBundles, api.AgentSkillBundle{
			Name: bundle.Name, Version: int32(bundle.Version),
		})
	}
	for _, secret := range p.Secrets {
		spec.EnvironmentSecrets = append(spec.EnvironmentSecrets, api.EnvironmentSecret{
			Variable: secret.Variable, SecretId: secret.SecretID, Version: int32(secret.Version), Key: secret.Key,
		})
	}
	return api.UpdateAgentRequest{
		BaseVersion:          int32(baseVersion),
		Name:                 p.Name,
		Description:          p.Description,
		ConfiguredModelId:    p.ModelID,
		EnvironmentVersionId: p.EnvironmentVersionID,
		Spec:                 spec,
	}
}

func (p AgentParams) harness() *api.AgentHarness {
	if p.Harness == "" {
		return nil
	}
	return api.AgentHarness(p.Harness).Ptr()
}

func (p AgentParams) builtinTools() []string {
	if p.BuiltinTools == nil {
		return nil
	}
	names := make([]string, len(p.BuiltinTools))
	for i, tool := range p.BuiltinTools {
		names[i] = string(tool)
	}
	return names
}

func (p AgentParams) limits() api.AgentLimits {
	return api.AgentLimits{MaxSteps: int32(p.MaxSteps), TimeoutMinutes: int32(p.TimeoutMinutes)}
}

func (p AgentParams) modelSettings() *api.AgentModelSettings {
	if p.MaxOutputTokens == 0 {
		return nil
	}
	return &api.AgentModelSettings{MaxOutputTokens: optionalNumber(p.MaxOutputTokens)}
}

func (p AgentParams) dynamicArtifacts() *api.DynamicArtifactPolicy {
	policy := p.DynamicArtifacts
	if policy == nil {
		return nil
	}

	result := api.NewDynamicArtifactPolicy()
	if policy.MinFiles != 0 {
		result.SetMinFiles(policy.MinFiles)
	}
	if policy.MaxFiles != 0 {
		result.SetMaxFiles(policy.MaxFiles)
	}
	return result
}

func (p AgentParams) artifacts() []api.AgentArtifactRequirement {
	artifacts := make([]api.AgentArtifactRequirement, 0, len(p.Artifacts))
	for _, artifact := range p.Artifacts {
		artifacts = append(artifacts, api.AgentArtifactRequirement{
			Name:      artifact.Name,
			FileName:  artifact.FileName,
			Required:  !artifact.Optional,
			MediaType: optional(artifact.MediaType),
		})
	}
	return artifacts
}

func (p AgentParams) mcpConnections() []api.AgentMCPConnection {
	connections := make([]api.AgentMCPConnection, 0, len(p.MCPConnections))
	for _, connection := range p.MCPConnections {
		connections = append(connections, api.AgentMCPConnection{
			ConnectionName: connection.Name, AllowedTools: connection.AllowedTools,
		})
	}
	return connections
}

func agentSettings(agent *api.Agent) AgentParams {
	version := agent.CurrentVersion
	settings := AgentParams{
		Name:                 agent.Name,
		Description:          agent.Description,
		ModelID:              version.ConfiguredModelId,
		EnvironmentVersionID: version.EnvironmentVersionId,
		Harness:              Harness(version.Spec.GetHarness()),
		Instructions:         version.Spec.Instructions,
		InputSchema:          version.Spec.InputSchema,
		OutputSchema:         version.Spec.OutputSchema,
		MaxSteps:             int(version.Spec.Limits.MaxSteps),
		TimeoutMinutes:       int(version.Spec.Limits.TimeoutMinutes),
	}
	if tools := version.Spec.BuiltinTools; tools != nil {
		settings.BuiltinTools = make([]BuiltinTool, len(tools))
		for i, name := range tools {
			settings.BuiltinTools[i] = BuiltinTool(name)
		}
	}
	if modelSettings := version.Spec.ModelSettings; modelSettings != nil {
		settings.MaxOutputTokens = int(modelSettings.GetMaxOutputTokens())
	}
	if policy := version.Spec.DynamicArtifacts; policy != nil {
		settings.DynamicArtifacts = &DynamicArtifactPolicy{
			MinFiles: policy.GetMinFiles(),
			MaxFiles: policy.GetMaxFiles(),
		}
	}
	for _, artifact := range version.Spec.Artifacts {
		settings.Artifacts = append(settings.Artifacts, AgentArtifact{
			Name:      artifact.Name,
			FileName:  artifact.FileName,
			Optional:  !artifact.Required,
			MediaType: artifact.GetMediaType(),
		})
	}
	for _, bundle := range version.Spec.SkillBundles {
		settings.SkillBundles = append(settings.SkillBundles, AgentSkillBundle{
			Name: bundle.Name, Version: int(bundle.Version),
		})
	}
	for _, connection := range version.Spec.McpConnections {
		settings.MCPConnections = append(settings.MCPConnections, AgentMCPConnection{
			Name: connection.ConnectionName, AllowedTools: connection.AllowedTools,
		})
	}
	for _, secret := range version.Spec.EnvironmentSecrets {
		settings.Secrets = append(settings.Secrets, AgentSecret{
			Variable: secret.Variable, SecretID: secret.SecretId, Version: int(secret.Version), Key: secret.Key,
		})
	}
	return settings
}

func optionalNumber(value int) *int32 {
	if value == 0 {
		return nil
	}
	number := int32(value)
	return &number
}
