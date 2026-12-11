package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func PresentUser(user models.User) api.User {
	return api.User{
		Id:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		HasPassword: user.PasswordHash != nil,
	}
}

func PresentSignedInUser(signedIn services.SignedInUser) api.SignedInUser {
	return api.SignedInUser{
		User:                  PresentUser(*signedIn.User),
		AccessToken:           signedIn.AccessToken,
		AccessTokenExpiresAt:  signedIn.AccessTokenExpiresAt,
		RefreshToken:          signedIn.RefreshToken,
		RefreshTokenExpiresAt: signedIn.RefreshTokenExpiresAt,
	}
}
