package converters

import (
	api "github.com/axernel-labs/axernel/apis/backend"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/services"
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
