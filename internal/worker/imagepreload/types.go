package imagepreload

import (
	"context"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
)

type ImagePreloadDiscovery interface {
	Discover(ctx context.Context) ([]string, error)
}

type ImagePreloaders interface {
	New(ctx context.Context, provider *models.ComputeProvider) (compute.ImagePreloader, error)
}

type ImagePreloadOperand struct {
	ID string
}
