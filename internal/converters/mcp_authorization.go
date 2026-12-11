package converters

import (
	api "github.com/axernel-labs/axernel/apis/backend"
	"github.com/axernel-labs/axernel/internal/services"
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
