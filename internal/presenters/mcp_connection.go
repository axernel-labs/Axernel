package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentMCPConnection(connection models.MCPConnection) api.MCPConnection {
	result := api.MCPConnection{
		Id:             connection.ID,
		OrgId:          connection.OrgID,
		Name:           connection.Name,
		EndpointUrl:    connection.EndpointURL,
		Transport:      api.MCPTransport(connection.Transport),
		Authentication: presentMCPAuthentication(connection.Authentication),
		CreatedAt:      connection.CreatedAt,
		UpdatedAt:      connection.UpdatedAt,
	}

	if connection.Description != "" {
		result.Description = &connection.Description
	}

	return result
}

func PresentMCPConnectionList(
	result *stores.PaginatedResult[models.MCPConnection],
) api.MCPConnectionList {
	items := make([]api.MCPConnection, 0, len(result.Items))
	for _, connection := range result.Items {
		items = append(items, PresentMCPConnection(connection))
	}

	return api.MCPConnectionList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentMCPAuthentication(
	authentication models.MCPAuthentication,
) api.MCPAuthentication {
	result := api.MCPAuthentication{
		Type: api.MCPAuthenticationType(authentication.Type),
	}

	if authentication.Headers != nil {
		result.Headers = &api.MCPHeaderAuthentication{
			RequiredHeaders: authentication.Headers.RequiredHeaders,
		}
	}

	if authentication.OAuth != nil {
		result.Oauth = presentMCPOAuthConfiguration(*authentication.OAuth)
	}

	return result
}

func presentMCPOAuthConfiguration(
	configuration models.MCPOAuthConfiguration,
) *api.MCPOAuthConfiguration {
	result := &api.MCPOAuthConfiguration{
		ClientSecretId: configuration.ClientSecretID,
		Scopes:         configuration.Scopes,
	}

	if configuration.ClientID != "" {
		result.ClientId = &configuration.ClientID
	}
	if configuration.AuthorizationURL != "" {
		result.AuthorizationUrl = &configuration.AuthorizationURL
	}
	if configuration.TokenURL != "" {
		result.TokenUrl = &configuration.TokenURL
	}

	return result
}
