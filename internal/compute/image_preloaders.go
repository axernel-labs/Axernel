package compute

import (
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/compute/docker"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	computeapi "github.com/Stackdome/Axernel-Strands/pkg/compute"
)

type ImagePreloaders struct{}

func NewImagePreloaders() *ImagePreloaders {
	return &ImagePreloaders{}
}

func (p *ImagePreloaders) New(provider *models.ComputeProvider) (computeapi.ImagePreloader, error) {
	switch provider.Type {
	case models.ComputeProviderDocker:
		return docker.NewProvider(docker.ProviderSpec{
			Host:    provider.Configuration.Docker.Host,
			Network: provider.Configuration.Docker.Network,
		})
	default:
		return nil, fmt.Errorf(
			"compute provider type %q does not support image preloading",
			provider.Type,
		)
	}
}
