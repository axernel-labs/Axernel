package environment

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func (e *environmentImpl) seedPlatformResources(ctx context.Context) error {
	systemCtx := auth.WithIdentity(ctx, auth.Identity{
		AuthMethod: auth.AuthMethodSystem,
	})

	if err := e.seedPlatformEnvironments(systemCtx); err != nil {
		return err
	}

	if err := e.seedPlatformComputeProviders(systemCtx); err != nil {
		return err
	}

	return e.seedPlatformModels(systemCtx)
}

func resolveSeedCredentials(variables map[string]string) (models.SecretData, error) {
	credentials := make(models.SecretData, len(variables))
	for key, variable := range variables {
		if strings.TrimSpace(variable) == "" {
			return nil, fmt.Errorf("environment variable name for credential %q is required", key)
		}

		value, found := os.LookupEnv(variable)
		if !found || strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("credential environment variable %q is missing or blank", variable)
		}
		credentials[key] = value
	}

	return credentials, nil
}
