package services

import (
	"context"

	"github.com/axernel-labs/axernel/internal/models"
)

type ComputeProviderCredentialVerifier interface {
	// ResolveIdentity returns nil when the provider type has no identity.
	ResolveIdentity(
		ctx context.Context,
		provider models.ComputeProvider,
		credentials models.SecretData,
	) (*string, error)
	Verify(ctx context.Context, provider models.ComputeProvider, credentials models.SecretData) error
}
