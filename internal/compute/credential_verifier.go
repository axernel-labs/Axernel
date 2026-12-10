package compute

import (
	"context"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/compute/modal"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

const credentialVerificationTimeout = 10 * time.Second

type CredentialVerifier struct{}

func (CredentialVerifier) Verify(
	ctx context.Context,
	provider models.ComputeProvider,
	credentials models.SecretData,
) error {
	if provider.Type != models.ComputeProviderModal {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, credentialVerificationTimeout)
	defer cancel()

	// The Modal SDK can spend a minute connecting and takes no context for it, so the check runs beside the limit.
	answer := make(chan error, 1)
	go func() { answer <- verifyModalAccess(ctx, provider, credentials) }()

	select {
	case err := <-answer:
		return err
	case <-ctx.Done():
		return fmt.Errorf("verify Modal credentials: %w", ctx.Err())
	}
}

func verifyModalAccess(ctx context.Context, provider models.ComputeProvider, credentials models.SecretData) error {
	client, err := modal.NewProvider(modal.ProviderSpec{
		AppName:     provider.Configuration.Modal.AppName,
		Environment: provider.Configuration.Modal.Environment,
		TokenID:     credentials[models.ModalCredentialTokenID],
		TokenSecret: credentials[models.ModalCredentialTokenSecret],
	})
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	return client.VerifyAccess(ctx)
}
