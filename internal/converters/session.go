package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"maps"
)

func ConvertCreateSessionRequest(
	request api.CreateSessionRequest,
) services.CreateSessionInput {
	return services.CreateSessionInput{
		Metadata:                  request.GetMetadata(),
		AgentVersionID:            request.AgentVersionId,
		ComputeProviderID:         request.ComputeProviderId,
		CheckpointEnabled:         request.CheckpointEnabled,
		Name:                      request.GetName(),
		ComputeIdleTimeoutMinutes: request.ComputeIdleTimeoutMinutes,
		MCPCredentials:            convertMCPCredentials(request.McpCredentials),
		Attachments:               convertAttachments(request.Attachments),
		Secrets:                   maps.Clone(request.GetSecrets()),
	}
}

func convertMCPCredentials(
	suppliedCredentials []api.MCPCredentialsInput,
) []services.MCPCredentialsInput {
	credentials := make([]services.MCPCredentialsInput, 0, len(suppliedCredentials))

	for _, supplied := range suppliedCredentials {
		credentials = append(credentials, services.MCPCredentialsInput{
			ConnectionName:  supplied.ConnectionName,
			AuthorizationID: supplied.AuthorizationId,
			Headers:         maps.Clone(supplied.GetHeaders()),
		})
	}

	return credentials
}
