package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentComputeProvider(provider models.ComputeProvider) api.ComputeProvider {
	return api.ComputeProvider{
		Id:                 provider.ID,
		Owner:              presentComputeProviderOwner(provider),
		OrgId:              provider.OrgID,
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

func presentComputeProviderOwner(provider models.ComputeProvider) api.ComputeProviderOwner {
	if provider.IsPlatformManaged() {
		return api.COMPUTE_PROVIDER_OWNER_PLATFORM
	}
	return api.COMPUTE_PROVIDER_OWNER_ORGANISATION
}

func PresentComputeProviderList(result *stores.PaginatedResult[models.ComputeProvider]) api.ComputeProviderList {
	items := make([]api.ComputeProvider, 0, len(result.Items))
	for _, provider := range result.Items {
		items = append(items, PresentComputeProvider(provider))
	}

	return api.ComputeProviderList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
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
