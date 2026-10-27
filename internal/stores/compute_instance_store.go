package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ComputeInstanceStore interface {
	Create(ctx context.Context, instance *models.ComputeInstance) (*models.ComputeInstance, error)
	Get(ctx context.Context, instanceID string) (*models.ComputeInstance, error)
	UpdateStatus(ctx context.Context, instanceID string, status models.ComputeInstanceStatus) error
}
