package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func CreateModelProvider(request api.CreateModelProviderRequest) services.CreateModelProviderParams {
	return services.CreateModelProviderParams{
		Name:        request.Name,
		APIFormat:   models.ModelAPIFormat(request.ApiFormat),
		BaseURL:     request.BaseUrl,
		Credentials: models.SecretData(request.Credentials),
	}
}

func RotateModelProviderCredentials(request api.RotateModelProviderCredentialsRequest) models.SecretData {
	return models.SecretData(request.Credentials)
}
