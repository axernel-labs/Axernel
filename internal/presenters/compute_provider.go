package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func PresentComputeProvider(provider models.ComputeProvider) api.ComputeProvider {
	return api.ComputeProvider{
		Id:                 provider.ID,
		OrgId:              *provider.OrgID,
		Name:               provider.Name,
		MaxLifetimeMinutes: provider.MaxLifetimeMinutes,
		IdleTimeoutMinutes: provider.IdleTimeoutMinutes,
		PreloadImages:      provider.PreloadImages,
		Type:               api.ComputeProviderType(provider.Type),
		Configuration:      presentComputeProviderConfiguration(provider.Configuration),
		DeletionTimestamp:  provider.DeletionTimestamp,
		CreatedAt:          provider.CreatedAt,
		UpdatedAt:          provider.UpdatedAt,
	}
}

func presentComputeProviderConfiguration(
	configuration models.ComputeProviderConfiguration,
) api.ComputeProviderConfiguration {
	var result api.ComputeProviderConfiguration

	if configuration.Docker != nil {
		result.Docker = &api.DockerProviderConfiguration{
			Host: configuration.Docker.Host,
		}
		if configuration.Docker.Network != "" {
			result.Docker.Network = &configuration.Docker.Network
		}
	}

	if configuration.Modal != nil {
		result.Modal = &api.ModalProviderConfiguration{
			AppName: configuration.Modal.AppName,
		}
		if configuration.Modal.Environment != "" {
			result.Modal.Environment = &configuration.Modal.Environment
		}
	}

	if configuration.OpenSandbox != nil {
		result.Opensandbox = &api.OpenSandboxProviderConfiguration{
			BaseUrl: configuration.OpenSandbox.BaseURL,
		}
	}

	return result
}
