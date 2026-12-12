package converters

import (
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/sdk/go/api"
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
