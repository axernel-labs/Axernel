package stores

import (
	"context"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/models"
)

type LinkedAccountStore interface {
	Create(ctx context.Context, account *models.LinkedAccount) error
	GetByProviderAndAccountID(
		ctx context.Context, provider auth.OAuthProvider, providerAccountID string,
	) (*models.LinkedAccount, error)
}
