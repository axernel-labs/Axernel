package compute

import (
	"context"
	"fmt"
	"time"

	"github.com/axernel-labs/axernel/internal/compute/modal"
	"github.com/axernel-labs/axernel/internal/models"
)

const credentialVerificationTimeout = 10 * time.Second

type CredentialVerifier struct{}

func (CredentialVerifier) ResolveIdentity(
	ctx context.Context,
	provider models.ComputeProvider,
	credentials models.SecretData,
) (*string, error) {
	if provider.Type != models.ComputeProviderModal {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, credentialVerificationTimeout)
	defer cancel()

	client, err := openModalClient(ctx, provider, credentials)
	if err != nil {
		return nil, err
	}
	defer func() { _ = client.Close() }()

	identity, err := client.Identity(ctx)
	if err != nil {
		return nil, err
	}
	return &identity, nil
}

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

	client, err := openModalClient(ctx, provider, credentials)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	return client.VerifyAccess(ctx)
}

type modalClientResult struct {
	client *modal.Provider
	err    error
}

// The Modal SDK can spend a minute connecting and takes no context for it, so it connects beside the limit.
func openModalClient(
	ctx context.Context,
	provider models.ComputeProvider,
	credentials models.SecretData,
) (*modal.Provider, error) {
	opened := make(chan modalClientResult, 1)
	go func() {
		client, err := modal.NewProvider(modal.ProviderSpec{
			AppName:     provider.Configuration.Modal.AppName,
			Environment: provider.Configuration.Modal.Environment,
			TokenID:     credentials[models.ModalCredentialTokenID],
			TokenSecret: credentials[models.ModalCredentialTokenSecret],
		})
		opened <- modalClientResult{client: client, err: err}
	}()

	select {
	case result := <-opened:
		return result.client, result.err
	case <-ctx.Done():
		go closeLateModalClient(opened)
		return nil, fmt.Errorf("connect to Modal: %w", ctx.Err())
	}
}

func closeLateModalClient(opened <-chan modalClientResult) {
	if result := <-opened; result.client != nil {
		_ = result.client.Close()
	}
}
