package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func PresentModelProvider(provider models.ModelProvider) api.ModelProvider {
	return api.ModelProvider{
		Id:         provider.ID,
		Owner:      presentModelProviderOwner(provider),
		OrgId:      provider.OrgID,
		Name:       provider.Name,
		ApiFormat:  api.ModelAPIFormat(provider.APIFormat),
		BaseUrl:    provider.BaseURL,
		Generation: provider.Generation,
		Status: api.ModelProviderStatus{
			Conditions: presentModelProviderConditions(provider.Status.Conditions),
		},
		CreatedAt: provider.CreatedAt,
		UpdatedAt: provider.UpdatedAt,
	}
}

func presentModelProviderConditions(conditions []metav1.Condition) []api.ModelProviderCondition {
	var presented []api.ModelProviderCondition
	for _, condition := range conditions {
		presented = append(presented, api.ModelProviderCondition{
			Type:               condition.Type,
			Status:             string(condition.Status),
			ObservedGeneration: condition.ObservedGeneration,
			LastTransitionTime: condition.LastTransitionTime.Time,
			Reason:             condition.Reason,
			Message:            condition.Message,
		})
	}
	return presented
}

func presentModelProviderOwner(provider models.ModelProvider) api.ModelProviderOwner {
	if provider.IsPlatformManaged() {
		return api.MODEL_PROVIDER_OWNER_PLATFORM
	}
	return api.MODEL_PROVIDER_OWNER_ORGANISATION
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
