package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ComputeProviderStore interface {
	Create(ctx context.Context, provider *models.ComputeProvider) (*models.ComputeProvider, error)
	Get(ctx context.Context, providerID string) (*models.ComputeProvider, error)
}
