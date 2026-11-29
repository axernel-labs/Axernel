package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateSecretRequest(request api.CreateSecretRequest) services.CreateProjectSecretInput {
	return services.CreateProjectSecretInput{
		Name:        request.Name,
		Description: request.GetDescription(),
		Data:        models.SecretData(request.Data),
	}
}

func ConvertUpdateSecretRequest(request api.UpdateSecretRequest) services.UpdateProjectSecretInput {
	input := services.UpdateProjectSecretInput{
		BaseVersion: int(request.BaseVersion),
		Name:        request.Name,
		Description: request.Description,
	}
	if request.Data != nil {
		input.Data = models.SecretData(*request.Data)
	}
	return input
}
