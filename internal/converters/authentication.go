package converters

import (
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

func ConvertSignupRequest(request api.SignupRequest) services.SignupInput {
	return services.SignupInput{
		Name:             request.Name,
		Email:            request.Email,
		Password:         request.Password,
		OrganisationName: request.OrganisationName,
	}
}
