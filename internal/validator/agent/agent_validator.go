package agent

import (
	"context"
	"fmt"
	"strings"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/validator"
)

type agentValidator struct {
	maxArtifactsPerRun int32
}

func NewAgentValidator(maxArtifactsPerRun int32) validator.AgentValidator {
	return &agentValidator{
		maxArtifactsPerRun: maxArtifactsPerRun,
	}
}

func (v *agentValidator) ValidateSpec(ctx context.Context, spec models.AgentSpec) error {
	if err := validateRequiredFields(spec); err != nil {
		return err
	}
	if spec.Harness != models.AgentHarnessPi && spec.Harness != models.AgentHarnessStrands {
		return apperrors.InvalidRequest(fmt.Sprintf("Unsupported agent harness %q.", spec.Harness))
	}
	if err := validateBuiltinTools(spec.BuiltinTools); err != nil {
		return err
	}
	if err := validateLimits(spec); err != nil {
		return err
	}
	if err := validateSchemas(spec); err != nil {
		return err
	}
	return v.validateArtifacts(spec)
}

func validateBuiltinTools(tools models.BuiltinTools) error {
	seen := make(map[models.BuiltinTool]bool, len(tools))

	for _, tool := range tools {
		if !tool.Valid() {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Unsupported built-in tool %q.", tool),
			)
		}

		if seen[tool] {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Duplicate built-in tool %q.", tool),
			)
		}

		seen[tool] = true
	}

	return nil
}

func (v *agentValidator) ValidateMCPConnections(selections []validator.AgentMCPConnectionInput) error {
	seenConnections := make(map[string]struct{}, len(selections))

	for _, selection := range selections {
		if strings.TrimSpace(selection.ConnectionName) == "" {
			return apperrors.InvalidRequest("MCP connection name is required.")
		}
		if _, exists := seenConnections[selection.ConnectionName]; exists {
			return apperrors.InvalidRequest(fmt.Sprintf("Duplicate MCP connection %q.", selection.ConnectionName))
		}
		seenConnections[selection.ConnectionName] = struct{}{}

		if err := validateAllowedTools(selection.AllowedTools); err != nil {
			return err
		}
	}

	return nil
}

func (v *agentValidator) ValidateSkillBundles(selections []validator.AgentSkillBundleInput) error {
	seenNames := make(map[string]struct{}, len(selections))

	for _, selection := range selections {
		if strings.TrimSpace(selection.Name) == "" {
			return apperrors.InvalidRequest("Skill bundle name is required.")
		}
		if selection.Version != nil && *selection.Version <= 0 {
			return apperrors.InvalidRequest("Skill bundle version must be positive.")
		}
		if _, exists := seenNames[selection.Name]; exists {
			return apperrors.InvalidRequest(fmt.Sprintf("Duplicate skill bundle %q.", selection.Name))
		}

		seenNames[selection.Name] = struct{}{}
	}

	return nil
}

func (v *agentValidator) ValidateEnvironmentSecrets(
	secrets []validator.EnvironmentSecretInput,
	environmentVariables map[string]string,
) error {
	seenVariables := make(map[string]struct{}, len(secrets))

	for _, secret := range secrets {
		if err := validator.ValidateEnvironmentVariableName(secret.Variable); err != nil {
			return err
		}
		if secret.Version != nil && *secret.Version <= 0 {
			return apperrors.InvalidRequest("Secret version must be positive.")
		}
		if _, exists := seenVariables[secret.Variable]; exists {
			return apperrors.InvalidRequest(fmt.Sprintf("Duplicate secret variable %q.", secret.Variable))
		}
		if err := validator.ValidateNotSetByEnvironment(secret.Variable, environmentVariables); err != nil {
			return err
		}

		seenVariables[secret.Variable] = struct{}{}
	}

	return nil
}

func validateRequiredFields(spec models.AgentSpec) error {
	if strings.TrimSpace(spec.Instructions) == "" {
		return apperrors.InvalidRequest("Agent instructions are required.")
	}
	return nil
}

func validateLimits(spec models.AgentSpec) error {
	switch {
	case spec.Limits.MaxSteps <= 0:
		return apperrors.InvalidRequest("Maximum steps must be positive.")
	case spec.Limits.TimeoutMinutes <= 0:
		return apperrors.InvalidRequest("Timeout minutes must be positive.")
	default:
		return nil
	}
}

func validateAllowedTools(tools []string) error {
	if len(tools) == 0 {
		return apperrors.InvalidRequest("Select at least one MCP tool.")
	}

	seenTools := make(map[string]struct{}, len(tools))
	for _, tool := range tools {
		switch {
		case strings.TrimSpace(tool) == "":
			return apperrors.InvalidRequest("MCP tool names must not be blank.")
		case tool == models.MCPAllTools && len(tools) != 1:
			return apperrors.InvalidRequest("Select either all MCP tools or individual tool names.")
		}

		if _, exists := seenTools[tool]; exists {
			return apperrors.InvalidRequest(fmt.Sprintf("Duplicate MCP tool %q.", tool))
		}
		seenTools[tool] = struct{}{}
	}

	return nil
}
