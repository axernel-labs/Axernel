package docker

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/moby/moby/client"
)

type ProviderSpec struct {
	Host string
}

type Provider struct {
	client *client.Client
}

var _ compute.ImagePreloader = (*Provider)(nil)

func NewProvider(spec ProviderSpec) (*Provider, error) {
	dockerClient, err := client.New(
		client.WithHost(spec.Host),
	)
	if err != nil {
		return nil, fmt.Errorf("create Docker client: %w", err)
	}

	return &Provider{
		client: dockerClient,
	}, nil
}

func (p *Provider) PreloadImage(ctx context.Context, image string) error {
	response, err := p.client.ImagePull(ctx, image, client.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("start pulling image %q: %w", image, err)
	}

	if err := response.Wait(ctx); err != nil {
		return fmt.Errorf("pull image %q: %w", image, err)
	}

	return nil
}

func (p *Provider) Close() error {
	return p.client.Close()
}
