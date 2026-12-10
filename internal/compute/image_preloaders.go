package compute

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/compute/docker"
	"github.com/Stackdome/Axernel-Strands/internal/compute/modal"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	computeapi "github.com/Stackdome/Axernel-Strands/pkg/compute"
)

type CredentialResolver interface {
	ResolveInternalData(ctx context.Context, orgID *string, secretID string) (models.SecretData, error)
}

type ImagePreloadersSpec struct {
	Credentials CredentialResolver
}

type ImagePreloaders struct {
	credentials CredentialResolver
}

func NewImagePreloaders(spec ImagePreloadersSpec) *ImagePreloaders {
	return &ImagePreloaders{credentials: spec.Credentials}
}

func (p *ImagePreloaders) New(ctx context.Context, provider *models.ComputeProvider) (computeapi.ImagePreloader, error) {
	switch provider.Type {
	case models.ComputeProviderDocker:
		return docker.NewProvider(docker.ProviderSpec{
			Host:    provider.Configuration.Docker.Host,
			Network: provider.Configuration.Docker.Network,
		})
	case models.ComputeProviderModal:
		if provider.CredentialSecretID == nil {
			return nil, fmt.Errorf("compute provider %s has no credentials", provider.ID)
		}
		credentials, err := p.credentials.ResolveInternalData(ctx, provider.OrgID, *provider.CredentialSecretID)
		if err != nil {
			return nil, err
		}
		return modal.NewProvider(modal.ProviderSpec{
			AppName:     provider.Configuration.Modal.AppName,
			Environment: provider.Configuration.Modal.Environment,
			TokenID:     credentials[models.ModalCredentialTokenID],
			TokenSecret: credentials[models.ModalCredentialTokenSecret],
		})
	default:
		return nil, fmt.Errorf(
			"compute provider type %q does not support image preloading",
			provider.Type,
		)
	}
}
