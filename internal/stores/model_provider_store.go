package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ModelProviderStore interface {
	Create(ctx context.Context, provider *models.ModelProvider) error
	Get(ctx context.Context, id string) (*models.ModelProvider, error)
}
