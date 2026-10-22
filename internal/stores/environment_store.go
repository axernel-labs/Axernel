package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type EnvironmentStore interface {
	Create(ctx context.Context, environment *models.Environment) error
	Get(ctx context.Context, id string) (*models.Environment, error)
}
