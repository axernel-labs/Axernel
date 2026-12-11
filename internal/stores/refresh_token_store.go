package stores

import (
	"context"
	"time"

	"github.com/axernel-labs/axernel/internal/models"
)

type RefreshTokenStore interface {
	Create(ctx context.Context, token *models.RefreshToken) error
	RevokeActive(ctx context.Context, tokenHash string, revokedAt time.Time) (*models.RefreshToken, error)
	RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error
}
