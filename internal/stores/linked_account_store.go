package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type LinkedAccountStore interface {
	Create(ctx context.Context, account *models.LinkedAccount) error
	GetByProviderAndAccountID(
		ctx context.Context, provider auth.OAuthProvider, providerAccountID string,
	) (*models.LinkedAccount, error)
}
