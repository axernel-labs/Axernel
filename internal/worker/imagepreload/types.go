package imagepreload

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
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
