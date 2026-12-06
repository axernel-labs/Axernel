package validator

import (
	"context"
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type RunInput struct {
	Data        json.RawMessage   `json:"data,omitempty"`
	Reply       *models.RunReply  `json:"reply,omitempty"`
	Attachments []AttachmentInput `json:"attachments,omitempty"`
}

type AttachmentInput struct {
	FileID      string `json:"fileId"`
	Description string `json:"description,omitempty"`
}

type AgentMCPConnectionInput struct {
	ConnectionName string
	AllowedTools   []string
}

type AgentSkillBundleInput struct {
	Name    string
	Version *int32
}

type EnvironmentSecretInput struct {
	Variable string
	SecretID string
	Version  *int32
	Key      string
}

type MCPCredentialsInput struct {
	ConnectionName  string
	AuthorizationID *string
	Headers         map[string]string
}

type MCPCredentialsValidator interface {
	Validate(
		ctx context.Context,
		projectID string,
		agentMCPConnections []models.AgentMCPConnection,
		suppliedCredentials []MCPCredentialsInput,
	) error
}

type AgentValidator interface {
	ValidateSkillBundles(selections []AgentSkillBundleInput) error
	ValidateMCPConnections(selections []AgentMCPConnectionInput) error
	ValidateEnvironmentSecrets(secrets []EnvironmentSecretInput, environmentVariables map[string]string) error
	ValidateSpec(ctx context.Context, spec models.AgentSpec) error
	ValidateModelSettings(settings models.AgentModelSettings, model models.ConfiguredModel) error
}

type MCPConnectionValidator interface {
	Validate(ctx context.Context, connection models.MCPConnection) error
	ValidateClientSecret(authentication models.MCPAuthentication, clientSecret *string) error
}

type MCPAuthorizationValidator interface {
	Validate(
		ctx context.Context,
		authorization models.MCPAuthorization,
		headers map[string]string,
	) error
}

type APITokenValidator interface {
	Validate(ctx context.Context, token models.APIToken) error
}

type ModelUsagePolicyValidator interface {
	Validate(policy models.ModelUsagePolicy) error
}

type RunValidator interface {
	ValidateTimeoutMinutes(timeoutMinutes *int32) error
	ValidateCreateInput(
		ctx context.Context,
		sessionID string,
		idempotencyKey string,
		input RunInput,
		inputSchema json.RawMessage,
	) error
}

type InlineSkillSourceInput struct {
	Content string
}

type SkillBundleSourceInput struct {
	Type    models.SkillBundleSourceType
	Inline  *InlineSkillSourceInput
	Archive *models.ArchiveSkillSource
	GitHub  *models.GitHubSkillSource
}

type SkillBundleValidator interface {
	ValidateName(name string) error
	ValidateSource(ctx context.Context, orgID string, source SkillBundleSourceInput) error
}

type EnvironmentValidator interface {
	Validate(name string, spec models.EnvironmentSpec) error
}

type ProjectSecretValidator interface {
	ValidateCreate(name string, data models.SecretData) error
	ValidateUpdate(name string, data models.SecretData) error
}
