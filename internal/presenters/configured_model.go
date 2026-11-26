package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentConfiguredModel(model models.ConfiguredModel) api.ConfiguredModel {
	return api.ConfiguredModel{
		Id:         model.ID,
		Owner:      presentConfiguredModelOwner(model),
		ProviderId: model.ProviderID,
		ModelId:    model.ModelID,
		Name:       model.Name,
		Spec:       presentConfiguredModelSpec(model.Spec),
		CreatedAt:  model.CreatedAt,
		UpdatedAt:  model.UpdatedAt,
	}
}

func presentConfiguredModelOwner(model models.ConfiguredModel) api.ConfiguredModelOwner {
	if model.IsPlatformManaged() {
		return api.CONFIGURED_MODEL_OWNER_PLATFORM
	}
	return api.CONFIGURED_MODEL_OWNER_ORGANISATION
}

func presentConfiguredModelSpec(spec models.ConfiguredModelSpec) api.ConfiguredModelSpec {
	return api.ConfiguredModelSpec{
		ContextWindowLimit:     spec.ContextWindowLimit,
		MaxOutputTokens:        spec.MaxOutputTokens,
		DefaultMaxOutputTokens: spec.DefaultMaxOutputTokens,
		Capabilities: api.ModelCapabilities{
			ToolCalling: spec.Capabilities.ToolCalling,
			Streaming:   spec.Capabilities.Streaming,
		},
		DisplayPricing: presentDisplayPricing(spec.DisplayPricing),
	}
}

func presentDisplayPricing(pricing *models.DisplayPricing) *api.DisplayPricing {
	if pricing == nil {
		return nil
	}

	return &api.DisplayPricing{
		Kind:                       string(pricing.Kind),
		Currency:                   pricing.Currency,
		InputPerMillionTokens:      pricing.InputPerMillionTokens,
		OutputPerMillionTokens:     pricing.OutputPerMillionTokens,
		CacheReadPerMillionTokens:  pricing.CacheReadPerMillionTokens,
		CacheWritePerMillionTokens: pricing.CacheWritePerMillionTokens,
	}
}

func PresentConfiguredModelList(result *stores.PaginatedResult[models.ConfiguredModel]) api.ConfiguredModelList {
	items := make([]api.ConfiguredModel, 0, len(result.Items))
	for _, model := range result.Items {
		items = append(items, PresentConfiguredModel(model))
	}

	return api.ConfiguredModelList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
