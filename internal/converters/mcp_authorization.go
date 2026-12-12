package converters

import (
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

func ConvertCreateMCPAuthorizationRequest(
	request api.CreateMCPAuthorizationRequest,
) services.CreateMCPAuthorizationInput {
	return services.CreateMCPAuthorizationInput{
		Name:    request.Name,
		Headers: request.GetHeaders(),
	}
}

func ConvertReplaceMCPAuthorizationHeadersRequest(
	request api.ReplaceMCPAuthorizationHeadersRequest,
) map[string]string {
	return request.GetHeaders()
}
