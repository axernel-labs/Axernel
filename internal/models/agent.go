package models

import (
	"encoding/json"
	"time"
)

type Agent struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID        string `gorm:"type:uuid;not null"`
	Name             string
	Description      string
	CurrentVersionID *string `gorm:"type:uuid"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CurrentVersion   *AgentVersion `gorm:"foreignKey:CurrentVersionID"`
}

type AgentVersion struct {
	ID                   string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AgentID              string `gorm:"type:uuid;not null"`
	Version              int
	ConfiguredModelID    string    `gorm:"type:uuid;not null"`
	EnvironmentVersionID string    `gorm:"type:uuid;not null"`
	Spec                 AgentSpec `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt            time.Time
}

type AgentHarness string

const (
	AgentHarnessPi      AgentHarness = "pi"
	AgentHarnessStrands AgentHarness = "strands"
)

type BuiltinTool string

const (
	BuiltinToolRead        BuiltinTool = "read"
	BuiltinToolWrite       BuiltinTool = "write"
	BuiltinToolEdit        BuiltinTool = "edit"
	BuiltinToolShell       BuiltinTool = "shell"
	BuiltinToolUpdateTasks BuiltinTool = "update_tasks"
)

func (tool BuiltinTool) Valid() bool {
	switch tool {
	case BuiltinToolRead,
		BuiltinToolWrite,
		BuiltinToolEdit,
		BuiltinToolShell,
		BuiltinToolUpdateTasks:
		return true
	default:
		return false
	}
}

type BuiltinTools []BuiltinTool

func BuiltinToolsFromNames(names []string) BuiltinTools {
	if names == nil {
		return nil
	}

	tools := make(BuiltinTools, len(names))
	for i, name := range names {
		tools[i] = BuiltinTool(name)
	}
	return tools
}

func (tools BuiltinTools) Names() []string {
	if tools == nil {
		return nil
	}

	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = string(tool)
	}
	return names
}

type AgentSpec struct {
	Harness            AgentHarness               `json:"harness"`
	BuiltinTools       BuiltinTools               `json:"builtinTools,omitzero"`
	SkillBundles       []AgentSkillBundle         `json:"skillBundles,omitempty"`
	MCPConnections     []AgentMCPConnection       `json:"mcpConnections,omitempty"`
	EnvironmentSecrets []EnvironmentSecret        `json:"environmentSecrets,omitempty"`
	Instructions       string                     `json:"instructions"`
	InputSchema        json.RawMessage            `json:"inputSchema,omitempty"`
	OutputSchema       json.RawMessage            `json:"outputSchema"`
	ModelSettings      AgentModelSettings         `json:"modelSettings"`
	Artifacts          []AgentArtifactRequirement `json:"artifacts,omitempty"`
	DynamicArtifacts   *DynamicArtifactPolicy     `json:"dynamicArtifacts,omitempty"`
	Limits             AgentLimits                `json:"limits"`
}

type AgentModelSettings struct {
	MaxOutputTokens *int32 `json:"maxOutputTokens,omitempty"`
}

type DynamicArtifactPolicy struct {
	MinFiles int32  `json:"minFiles,omitempty"`
	MaxFiles *int32 `json:"maxFiles,omitempty"`
}

type AgentArtifactRequirement struct {
	Name      string `json:"name"`
	FileName  string `json:"fileName"`
	Required  bool   `json:"required"`
	MediaType string `json:"mediaType,omitempty"`
}

type AgentLimits struct {
	MaxSteps       int32 `json:"maxSteps"`
	TimeoutMinutes int32 `json:"timeoutMinutes"`
}

type AgentMCPConnection struct {
	ConnectionID   string   `json:"connectionId"`
	ConnectionName string   `json:"connectionName"`
	AllowedTools   []string `json:"allowedTools"`
}

type AgentSkillBundle struct {
	BundleName      string `json:"bundleName"`
	BundleVersionID string `json:"bundleVersionId"`
	Version         int32  `json:"version"`
}

const MCPAllTools = "*"
