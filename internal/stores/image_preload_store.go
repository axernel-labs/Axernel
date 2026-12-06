package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ImagePreloadTarget struct {
	ProviderID string
	Image      string
}

type ImagePreloadStore interface {
	Ensure(ctx context.Context, providerID, image string) (*models.ImagePreload, error)
	Get(ctx context.Context, id string) (*models.ImagePreload, error)
	UpdateStatus(ctx context.Context, id string, status models.ImagePreloadStatus) error
	ListTargets(ctx context.Context) ([]ImagePreloadTarget, error)
	ListTargetsForEnvironment(ctx context.Context, environmentID string) ([]ImagePreloadTarget, error)
}
