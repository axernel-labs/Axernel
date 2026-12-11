package converters

import (
	api "github.com/axernel-labs/axernel/apis/backend"
	"github.com/axernel-labs/axernel/internal/services"
)

func ConvertSignupRequest(request api.SignupRequest) services.SignupInput {
	return services.SignupInput{
		Name:             request.Name,
		Email:            request.Email,
		Password:         request.Password,
		OrganisationName: request.OrganisationName,
	}
}
