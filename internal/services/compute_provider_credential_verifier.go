package services

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ComputeProviderCredentialVerifier interface {
	Verify(ctx context.Context, provider models.ComputeProvider, credentials models.SecretData) error
}

type StubComputeProviderCredentialVerifier struct{}

func (StubComputeProviderCredentialVerifier) Verify(
	ctx context.Context,
	provider models.ComputeProvider,
	credentials models.SecretData,
) error {
	return nil
}
