package environment

import (
	"context"
	"fmt"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/config"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

type preparedModelProviderSeed struct {
	Provider services.CreateModelProviderParams
	Models   []config.PlatformModelConfig
}

func (e *environmentImpl) seedPlatformModels(ctx context.Context) error {
	if e.Config.PlatformModelsFile == nil {
		return nil
	}

	configuration, err := config.LoadPlatformModels(*e.Config.PlatformModelsFile)
	if err != nil {
		return err
	}

	seeds, err := prepareModelProviderSeeds(*configuration)
	if err != nil {
		return err
	}

	for _, seed := range seeds {
		if err := e.seedModelProvider(ctx, seed); err != nil {
			return err
		}
	}

	return nil
}

func (e *environmentImpl) seedModelProvider(
	ctx context.Context,
	seed preparedModelProviderSeed,
) error {
	provider, err := e.Services.ModelProviderService.UpsertForPlatform(ctx, seed.Provider)
	if err != nil {
		return fmt.Errorf("seed platform model provider %q: %w", seed.Provider.Name, err)
	}

	for _, model := range seed.Models {
		_, err := e.Services.ConfiguredModelService.UpsertForPlatform(
			ctx,
			services.CreateConfiguredModelParams{
				ProviderID: provider.ID,
				ModelID:    model.ModelID,
				Name:       model.Name,
				Spec:       convertModelSpec(model.Spec),
			},
		)
		if err != nil {
			return fmt.Errorf("seed model %q for provider %q: %w", model.Name, provider.Name, err)
		}
	}

	return nil
}

func prepareModelProviderSeeds(
	configuration config.PlatformModelsConfig,
) ([]preparedModelProviderSeed, error) {
	if err := validateModelSeedNames(configuration); err != nil {
		return nil, err
	}

	seeds := make([]preparedModelProviderSeed, 0, len(configuration.Providers))
	for _, provider := range configuration.Providers {
		credentials, err := resolveSeedCredentials(provider.CredentialEnvironmentVariables)
		if err != nil {
			return nil, fmt.Errorf("prepare model provider %q: %w", provider.Name, err)
		}

		seeds = append(seeds, preparedModelProviderSeed{
			Provider: services.CreateModelProviderParams{
				Name:        provider.Name,
				APIFormat:   models.ModelAPIFormat(provider.APIFormat),
				BaseURL:     provider.BaseURL,
				Credentials: credentials,
			},
			Models: provider.Models,
		})
	}

	return seeds, nil
}

func validateModelSeedNames(configuration config.PlatformModelsConfig) error {
	providerNames := make(map[string]struct{}, len(configuration.Providers))

	for _, provider := range configuration.Providers {
		if strings.TrimSpace(provider.Name) == "" {
			return fmt.Errorf("model provider name is required")
		}
		if _, exists := providerNames[provider.Name]; exists {
			return fmt.Errorf("duplicate model provider name %q", provider.Name)
		}
		providerNames[provider.Name] = struct{}{}

		if err := validateConfiguredModelSeeds(provider.Models); err != nil {
			return fmt.Errorf("model provider %q: %w", provider.Name, err)
		}
	}

	return nil
}

func validateConfiguredModelSeeds(configuredModels []config.PlatformModelConfig) error {
	names := make(map[string]struct{}, len(configuredModels))
	modelIDs := make(map[string]struct{}, len(configuredModels))

	for _, model := range configuredModels {
		if strings.TrimSpace(model.Name) == "" {
			return fmt.Errorf("configured-model name is required")
		}
		if _, exists := names[model.Name]; exists {
			return fmt.Errorf("duplicate configured-model name %q", model.Name)
		}
		names[model.Name] = struct{}{}

		if _, exists := modelIDs[model.ModelID]; exists {
			return fmt.Errorf("duplicate configured-model modelId %q", model.ModelID)
		}
		modelIDs[model.ModelID] = struct{}{}
	}

	return nil
}

func convertModelSpec(spec config.PlatformModelSpec) models.ConfiguredModelSpec {
	return models.ConfiguredModelSpec{
		ContextWindowLimit:     spec.ContextWindowLimit,
		MaxOutputTokens:        spec.MaxOutputTokens,
		DefaultMaxOutputTokens: spec.DefaultMaxOutputTokens,
		Capabilities: models.ModelCapabilities{
			ToolCalling: spec.Capabilities.ToolCalling,
			Streaming:   spec.Capabilities.Streaming,
		},
		Pricing: convertModelPricing(spec.Pricing),
	}
}

func convertModelPricing(pricing config.ModelPricingConfig) models.ModelPricing {
	return models.ModelPricing{
		Currency:                   models.PricingCurrency(pricing.Currency),
		InputPerMillionTokens:      pricing.InputPerMillionTokens,
		OutputPerMillionTokens:     pricing.OutputPerMillionTokens,
		CacheReadPerMillionTokens:  pricing.CacheReadPerMillionTokens,
		CacheWritePerMillionTokens: pricing.CacheWritePerMillionTokens,
	}
}
