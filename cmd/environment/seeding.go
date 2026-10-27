package environment

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

func (e *environmentImpl) seedPlatformResources(ctx context.Context) error {
	systemCtx := auth.WithIdentity(ctx, auth.Identity{
		AuthMethod: auth.AuthMethodSystem,
	})

	if err := e.seedPlatformEnvironments(systemCtx); err != nil {
		return err
	}

	return e.seedPlatformComputeProviders(systemCtx)
}
