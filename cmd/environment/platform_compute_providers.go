package environment

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/config"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func (e *environmentImpl) seedPlatformComputeProviders(ctx context.Context) error {
	if e.Config.PlatformComputeProvidersFile == nil {
		return nil
	}

	configuration, err := config.LoadPlatformComputeProviders(*e.Config.PlatformComputeProvidersFile)
	if err != nil {
		return err
	}

	inputs, err := PrepareComputeProviderSeeds(*configuration)
	if err != nil {
		return err
	}

	var defaultProviderID string
	for _, input := range inputs {
		provider, err := e.Services.ComputeProviderService.UpsertForPlatform(ctx, input)
		if err != nil {
			return fmt.Errorf("seed platform compute provider %q: %w", input.Name, err)
		}

		if input.Name == configuration.DefaultProvider {
			defaultProviderID = provider.ID
		}
	}

	if err := e.Services.ComputeProviderService.SetDefaultForPlatform(ctx, defaultProviderID); err != nil {
		return fmt.Errorf("set default platform compute provider %q: %w", configuration.DefaultProvider, err)
	}

	return nil
}

func PrepareComputeProviderSeeds(
	configuration config.PlatformComputeProvidersConfig,
) ([]services.CreateComputeProviderInput, error) {
	if err := validateComputeProviderSeeds(configuration); err != nil {
		return nil, err
	}

	inputs := make([]services.CreateComputeProviderInput, 0, len(configuration.Providers))
	for _, provider := range configuration.Providers {
		credentials, err := resolveComputeProviderCredentials(provider.CredentialEnvironmentVariables)
		if err != nil {
			return nil, fmt.Errorf("prepare compute provider %q: %w", provider.Name, err)
		}

		inputs = append(inputs, services.CreateComputeProviderInput{
			Name:          provider.Name,
			Type:          models.ComputeProviderType(provider.Type),
			Configuration: convertComputeProviderConfiguration(provider.Configuration),
			PreloadImages: provider.PreloadImages,
			Credentials:   credentials,
		})
	}

	return inputs, nil
}

func validateComputeProviderSeeds(configuration config.PlatformComputeProvidersConfig) error {
	if strings.TrimSpace(configuration.DefaultProvider) == "" {
		return fmt.Errorf("default compute provider is required")
	}

	names := make(map[string]struct{}, len(configuration.Providers))
	for _, provider := range configuration.Providers {
		if strings.TrimSpace(provider.Name) == "" {
			return fmt.Errorf("compute provider name is required")
		}
		if _, exists := names[provider.Name]; exists {
			return fmt.Errorf("duplicate compute provider name %q", provider.Name)
		}
		names[provider.Name] = struct{}{}
	}

	if _, exists := names[configuration.DefaultProvider]; !exists {
		return fmt.Errorf("default compute provider %q is not defined", configuration.DefaultProvider)
	}

	return nil
}

func resolveComputeProviderCredentials(variables map[string]string) (models.SecretData, error) {
	credentials := make(models.SecretData, len(variables))
	for key, variable := range variables {
		if strings.TrimSpace(variable) == "" {
			return nil, fmt.Errorf("environment variable name for credential %q is required", key)
		}

		value, found := os.LookupEnv(variable)
		if !found || strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("credential environment variable %q is missing or blank", variable)
		}
		credentials[key] = value
	}

	return credentials, nil
}

func convertComputeProviderConfiguration(
	configuration config.ComputeProviderConfiguration,
) models.ComputeProviderConfiguration {
	var result models.ComputeProviderConfiguration

	if configuration.Docker != nil {
		result.Docker = &models.DockerProviderConfiguration{
			Host: configuration.Docker.Host,
		}
	}

	if configuration.Modal != nil {
		result.Modal = &models.ModalProviderConfiguration{
			AppName:     configuration.Modal.AppName,
			Environment: configuration.Modal.Environment,
		}
	}

	if configuration.OpenSandbox != nil {
		result.OpenSandbox = &models.OpenSandboxProviderConfiguration{
			BaseURL: configuration.OpenSandbox.BaseURL,
		}
	}

	return result
}
