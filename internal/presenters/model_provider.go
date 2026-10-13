package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentModelProvider(provider models.ModelProvider) api.ModelProvider {
	return api.ModelProvider{
		Id:        provider.ID,
		OrgId:     *provider.OrgID,
		Name:      provider.Name,
		ApiFormat: api.ModelAPIFormat(provider.APIFormat),
		BaseUrl:   provider.BaseURL,
		CreatedAt: provider.CreatedAt,
		UpdatedAt: provider.UpdatedAt,
	}
}

func PresentModelProviderList(result *stores.PaginatedResult[models.ModelProvider]) api.ModelProviderList {
	items := make([]api.ModelProvider, 0, len(result.Items))
	for _, provider := range result.Items {
		items = append(items, PresentModelProvider(provider))
	}

	return api.ModelProviderList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
