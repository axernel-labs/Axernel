package stores

import (
	"context"

	"github.com/axernel-labs/axernel/internal/models"
)

type SessionMCPCredentialsStore interface {
	Create(
		ctx context.Context,
		credentials *models.SessionMCPCredentials,
	) (*models.SessionMCPCredentials, error)

	ListForSession(
		ctx context.Context,
		sessionID string,
	) ([]models.SessionMCPCredentials, error)
}
