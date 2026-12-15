package presenters

import (
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/sdk/go/api"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func PresentMCPAuthorization(authorization models.MCPAuthorization) api.MCPAuthorization {
	return api.MCPAuthorization{
		Id:           authorization.ID,
		ProjectId:    authorization.ProjectID,
		ConnectionId: authorization.ConnectionID,
		Name:         authorization.Name,
		Status: api.MCPAuthorizationStatus{
			LastVerifiedAt: authorization.Status.LastVerifiedAt,
			Conditions:     presentMCPAuthorizationConditions(authorization.Status.Conditions),
		},
		DeletionTimestamp: authorization.DeletionTimestamp,
		CreatedAt:         authorization.CreatedAt,
		UpdatedAt:         authorization.UpdatedAt,
	}
}

func PresentMCPAuthorizationList(
	result *stores.PaginatedResult[models.MCPAuthorization],
) api.MCPAuthorizationList {
	items := make([]api.MCPAuthorization, 0, len(result.Items))
	for _, authorization := range result.Items {
		items = append(items, PresentMCPAuthorization(authorization))
	}

	return api.MCPAuthorizationList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentMCPAuthorizationConditions(
	conditions []metav1.Condition,
) []api.MCPAuthorizationCondition {
	presented := make([]api.MCPAuthorizationCondition, 0, len(conditions))
	for _, condition := range conditions {
		converted := api.MCPAuthorizationCondition{
			Type:               condition.Type,
			Status:             string(condition.Status),
			LastTransitionTime: condition.LastTransitionTime.Time,
			Reason:             condition.Reason,
			Message:            condition.Message,
		}
		if condition.ObservedGeneration != 0 {
			converted.ObservedGeneration = &condition.ObservedGeneration
		}
		presented = append(presented, converted)
	}
	return presented
}

func PresentMCPAuthorizationConnectResult(result services.MCPAuthorizationConnectResult) api.MCPAuthorizationConnectResponse {
	return api.MCPAuthorizationConnectResponse{
		AuthorizationUrl: result.AuthorizationURL,
		ExpiresAt:        result.ExpiresAt,
	}
}
