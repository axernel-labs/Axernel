package agent

import (
	"fmt"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func (v *agentValidator) ValidateModelSettings(
	settings models.AgentModelSettings,
	model models.ConfiguredModel,
) error {
	if settings.MaxOutputTokens == nil {
		return nil
	}

	requested := *settings.MaxOutputTokens
	switch {
	case requested <= 0:
		return apperrors.InvalidRequest("Maximum output tokens must be positive.")
	case requested > model.Spec.ContextWindowLimit:
		return apperrors.InvalidRequest(fmt.Sprintf(
			"Maximum output tokens cannot exceed the model context window of %d.",
			model.Spec.ContextWindowLimit,
		))
	case model.Spec.MaxOutputTokens != nil && requested > *model.Spec.MaxOutputTokens:
		return apperrors.InvalidRequest(fmt.Sprintf(
			"Maximum output tokens cannot exceed the model limit of %d.",
			*model.Spec.MaxOutputTokens,
		))
	default:
		return nil
	}
}
