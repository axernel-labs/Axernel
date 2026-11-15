package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type RunMCPCredentialsStore interface {
	Delete(ctx context.Context, credentialsID string) error

	Create(
		ctx context.Context,
		credentials *models.RunMCPCredentials,
	) (*models.RunMCPCredentials, error)

	ListForRun(
		ctx context.Context,
		runID string,
	) ([]models.RunMCPCredentials, error)
}
