package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateMCPConnectionRequest(
	request api.CreateMCPConnectionRequest,
) services.CreateMCPConnectionParams {
	return services.CreateMCPConnectionParams{
		Name:              request.Name,
		Description:       request.GetDescription(),
		EndpointURL:       request.EndpointUrl,
		Transport:         models.MCPTransport(request.Transport),
		Authentication:    convertMCPAuthentication(request.Authentication),
		OAuthClientSecret: request.OauthClientSecret,
	}
}

func ConvertDiscoverMCPToolsRequest(
	request api.DiscoverMCPToolsRequest,
) services.DiscoverMCPToolsInput {
	return services.DiscoverMCPToolsInput{
		AuthorizationID: request.AuthorizationId,
		Headers:         request.GetHeaders(),
	}
}

func convertMCPAuthentication(
	authentication api.MCPAuthentication,
) models.MCPAuthentication {
	result := models.MCPAuthentication{
		Type: models.MCPAuthenticationType(authentication.Type),
	}

	if authentication.Headers != nil {
		result.Headers = &models.MCPHeaderAuthentication{
			RequiredHeaders: authentication.Headers.RequiredHeaders,
		}
	}

	if authentication.Oauth != nil {
		oauth := authentication.Oauth
		result.OAuth = &models.MCPOAuthConfiguration{
			ClientID:         oauth.GetClientId(),
			ClientSecretID:   oauth.ClientSecretId,
			AuthorizationURL: oauth.GetAuthorizationUrl(),
			TokenURL:         oauth.GetTokenUrl(),
			Scopes:           oauth.Scopes,
		}
	}

	return result
}
