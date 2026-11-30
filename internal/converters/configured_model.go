package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func CreateConfiguredModel(request api.CreateConfiguredModelRequest) services.CreateConfiguredModelParams {
	return services.CreateConfiguredModelParams{
		ProviderID: request.ProviderId,
		ModelID:    request.ModelId,
		Name:       request.Name,
		Spec:       configuredModelSpec(request.Spec),
	}
}

func configuredModelSpec(spec api.ConfiguredModelSpec) models.ConfiguredModelSpec {
	return models.ConfiguredModelSpec{
		ContextWindowLimit:     spec.ContextWindowLimit,
		MaxOutputTokens:        spec.MaxOutputTokens,
		DefaultMaxOutputTokens: spec.DefaultMaxOutputTokens,
		Capabilities: models.ModelCapabilities{
			ToolCalling: spec.Capabilities.ToolCalling,
			Streaming:   spec.Capabilities.Streaming,
		},
		Pricing: modelPricing(spec.Pricing),
	}
}

func ConfiguredModelPricing(request api.ModelPricing) models.ModelPricing {
	return modelPricing(request)
}

func modelPricing(pricing api.ModelPricing) models.ModelPricing {
	return models.ModelPricing{
		Currency:                   models.PricingCurrency(pricing.Currency),
		InputPerMillionTokens:      pricing.InputPerMillionTokens,
		OutputPerMillionTokens:     pricing.OutputPerMillionTokens,
		CacheReadPerMillionTokens:  pricing.CacheReadPerMillionTokens,
		CacheWritePerMillionTokens: pricing.CacheWritePerMillionTokens,
	}
}
