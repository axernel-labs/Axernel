package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/services"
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
