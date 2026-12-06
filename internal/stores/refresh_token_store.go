package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type RefreshTokenStore interface {
	Create(ctx context.Context, token *models.RefreshToken) error
	RevokeActive(ctx context.Context, tokenHash string, revokedAt time.Time) (*models.RefreshToken, error)
	RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error
}
