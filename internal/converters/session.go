package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateSessionRequest(
	request api.CreateSessionRequest,
) services.CreateSessionInput {
	return services.CreateSessionInput{
		AgentVersionID:            request.AgentVersionId,
		ComputeProviderID:         request.ComputeProviderId,
		CheckpointEnabled:         request.CheckpointEnabled,
		Name:                      request.GetName(),
		ComputeIdleTimeoutMinutes: request.ComputeIdleTimeoutMinutes,
	}
}
