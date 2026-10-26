package validator

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type AgentValidator interface {
	ValidateSpec(ctx context.Context, spec models.AgentSpec) error
	ValidateModelSettings(settings models.AgentModelSettings, model models.ConfiguredModel) error
}
