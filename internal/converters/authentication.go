package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertSignupRequest(request api.SignupRequest) services.SignupInput {
	return services.SignupInput{
		Name:             request.Name,
		Email:            request.Email,
		Password:         request.Password,
		OrganisationName: request.OrganisationName,
	}
}
