package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateComputeProviderRequest(
	request api.CreateComputeProviderRequest,
) services.CreateComputeProviderInput {
	return services.CreateComputeProviderInput{
		Name:               request.Name,
		MaxLifetimeMinutes: request.MaxLifetimeMinutes,
		IdleTimeoutMinutes: request.IdleTimeoutMinutes,
		PreloadImages:      request.GetPreloadImages(),
		Type:               models.ComputeProviderType(request.Type),
		Configuration:      convertComputeProviderConfiguration(request.Configuration),
		Credentials:        models.SecretData(request.GetCredentials()),
	}
}

func RotateComputeProviderCredentials(request api.RotateComputeProviderCredentialsRequest) models.SecretData {
	return models.SecretData(request.Credentials)
}

func convertComputeProviderConfiguration(
	configuration api.ComputeProviderConfiguration,
) models.ComputeProviderConfiguration {
	var result models.ComputeProviderConfiguration

	if configuration.Docker != nil {
		result.Docker = &models.DockerProviderConfiguration{
			Host:    configuration.Docker.Host,
			Network: configuration.Docker.GetNetwork(),
		}
	}

	if configuration.Modal != nil {
		result.Modal = &models.ModalProviderConfiguration{
			AppName:     configuration.Modal.AppName,
			Environment: configuration.Modal.GetEnvironment(),
		}
	}

	if configuration.Opensandbox != nil {
		result.OpenSandbox = &models.OpenSandboxProviderConfiguration{
			BaseURL: configuration.Opensandbox.BaseUrl,
		}
	}

	return result
}
