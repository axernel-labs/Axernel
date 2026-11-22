package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type RefreshTokenStore interface {
	Create(ctx context.Context, token *models.RefreshToken) error
}
