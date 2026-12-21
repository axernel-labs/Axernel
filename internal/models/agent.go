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

type AgentSpec struct {
	Harness            AgentHarness               `json:"harness"`
	SkillBundles       []AgentSkillBundle         `json:"skillBundles,omitempty"`
	MCPConnections     []AgentMCPConnection       `json:"mcpConnections,omitempty"`
	EnvironmentSecrets []EnvironmentSecret        `json:"environmentSecrets,omitempty"`
	Instructions       string                     `json:"instructions"`
	InputSchema        json.RawMessage            `json:"inputSchema,omitempty"`
	OutputSchema       json.RawMessage            `json:"outputSchema"`
	ModelSettings      AgentModelSettings         `json:"modelSettings"`
	Artifacts          []AgentArtifactRequirement `json:"artifacts,omitempty"`
	Limits             AgentLimits                `json:"limits"`
}

type AgentModelSettings struct {
	MaxOutputTokens *int32 `json:"maxOutputTokens,omitempty"`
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
