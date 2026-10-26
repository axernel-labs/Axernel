package agent

import (
	"context"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type agentValidator struct{}

func NewAgentValidator() validator.AgentValidator {
	return &agentValidator{}
}

func (v *agentValidator) ValidateSpec(ctx context.Context, spec models.AgentSpec) error {
	if err := validateRequiredFields(spec); err != nil {
		return err
	}
	if err := validateLimits(spec); err != nil {
		return err
	}
	if err := validateSchemas(spec); err != nil {
		return err
	}
	return validateArtifacts(spec.Artifacts)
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
