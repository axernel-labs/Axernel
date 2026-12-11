package services

import (
	"context"

	"github.com/axernel-labs/axernel/internal/models"
)

type ComputeProviderCredentialVerifier interface {
	Verify(ctx context.Context, provider models.ComputeProvider, credentials models.SecretData) error
}
