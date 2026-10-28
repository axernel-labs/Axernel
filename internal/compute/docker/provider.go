package docker

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"slices"
	"strconv"

	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

const (
	containerNamePrefix = "axernel-"
	instanceIDLabel     = "axernel.instance-id"
)

type ProviderSpec struct {
	Host string
}

type Provider struct {
	client *client.Client
}

var _ compute.Provider = (*Provider)(nil)

var _ compute.EndpointProvider = (*Provider)(nil)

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

func (p *Provider) Inspect(
	ctx context.Context,
	reference compute.InstanceReference,
) (compute.Instance, error) {
	containerReference := containerLookupReference(reference)

	result, err := p.client.ContainerInspect(
		ctx,
		containerReference,
		client.ContainerInspectOptions{},
	)
	if errdefs.IsNotFound(err) {
		return compute.Instance{State: compute.InstanceAbsent}, nil
	}
	if err != nil {
		return compute.Instance{}, fmt.Errorf(
			"inspect Docker container %q: %w",
			containerReference,
			err,
		)
	}

	observed := result.Container
	if err := verifyInstanceOwnership(observed, reference.InstanceID); err != nil {
		return compute.Instance{}, err
	}

	state, err := instanceState(observed.State.Status)
	if err != nil {
		return compute.Instance{}, err
	}

	return compute.Instance{
		ProviderResourceID: observed.ID,
		State:              state,
	}, nil
}

func (p *Provider) Create(ctx context.Context, request compute.CreateRequest) (compute.Instance, error) {
	instanceContainer, err := p.findOrCreateContainer(ctx, request)
	if err != nil {
		return compute.Instance{}, err
	}

	if instanceContainer.State.Status == container.StateCreated {
		if err := p.startContainer(ctx, instanceContainer.ID); err != nil {
			return compute.Instance{}, err
		}
	}

	return p.Inspect(ctx, compute.InstanceReference{
		InstanceID:         request.InstanceID,
		ProviderResourceID: instanceContainer.ID,
	})
}

func (p *Provider) Delete(ctx context.Context, reference compute.InstanceReference) error {
	containerReference := containerLookupReference(reference)
	ownedContainer, err := p.inspectOwnedContainer(ctx, containerReference, reference.InstanceID)
	if errdefs.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	_, err = p.client.ContainerRemove(ctx, ownedContainer.ID, client.ContainerRemoveOptions{Force: true})
	switch {
	case errdefs.IsNotFound(err):
		return nil
	case err != nil:
		return fmt.Errorf("remove container %q: %w", ownedContainer.ID, err)
	default:
		return nil
	}
}

func (p *Provider) GetServiceEndpoint(
	ctx context.Context,
	reference compute.InstanceReference,
	port int,
) (compute.Endpoint, error) {
	ownedContainer, err := p.inspectOwnedContainer(ctx, containerLookupReference(reference), reference.InstanceID)
	if err != nil {
		return compute.Endpoint{}, err
	}

	servicePort, err := network.ParsePort(strconv.Itoa(port) + "/tcp")
	if err != nil {
		return compute.Endpoint{}, fmt.Errorf("parse service port %d: %w", port, err)
	}

	bindings := ownedContainer.NetworkSettings.Ports[servicePort]
	if len(bindings) == 0 {
		return compute.Endpoint{}, fmt.Errorf("container %q has no published binding for port %d", ownedContainer.ID, port)
	}

	binding := bindings[0]
	address := net.JoinHostPort(binding.HostIP.String(), binding.HostPort)
	return compute.Endpoint{URL: "http://" + address}, nil
}

func (p *Provider) findOrCreateContainer(
	ctx context.Context,
	request compute.CreateRequest,
) (*container.InspectResponse, error) {
	existing, err := p.findInstanceContainer(ctx, request.InstanceID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	if err := p.ensureImageAvailable(ctx, request.Image); err != nil {
		return nil, err
	}
	options, err := containerCreateOptions(request)
	if err != nil {
		return nil, err
	}

	created, err := p.client.ContainerCreate(ctx, options)
	if err != nil {
		return p.findContainerAfterCreateError(ctx, request.InstanceID, err)
	}
	return p.inspectOwnedContainer(ctx, created.ID, request.InstanceID)
}

func (p *Provider) findInstanceContainer(ctx context.Context, instanceID string) (*container.InspectResponse, error) {
	observed, err := p.inspectOwnedContainer(ctx, containerName(instanceID), instanceID)
	if errdefs.IsNotFound(err) {
		return nil, nil
	}
	return observed, err
}

func (p *Provider) inspectOwnedContainer(
	ctx context.Context,
	reference string,
	instanceID string,
) (*container.InspectResponse, error) {
	result, err := p.client.ContainerInspect(ctx, reference, client.ContainerInspectOptions{})
	if err != nil {
		return nil, fmt.Errorf("inspect container %q: %w", reference, err)
	}
	if err := verifyInstanceOwnership(result.Container, instanceID); err != nil {
		return nil, err
	}
	return &result.Container, nil
}

func (p *Provider) findContainerAfterCreateError(
	ctx context.Context,
	instanceID string,
	createErr error,
) (*container.InspectResponse, error) {
	existing, lookupErr := p.findInstanceContainer(ctx, instanceID)
	if lookupErr != nil {
		return nil, errors.Join(createErr, lookupErr)
	}
	if existing != nil {
		return existing, nil
	}
	return nil, fmt.Errorf("create instance container: %w", createErr)
}

func (p *Provider) startContainer(ctx context.Context, containerID string) error {
	_, err := p.client.ContainerStart(ctx, containerID, client.ContainerStartOptions{})
	if err != nil {
		return fmt.Errorf("start container %q: %w", containerID, err)
	}
	return nil
}

func (p *Provider) ensureImageAvailable(ctx context.Context, image string) error {
	_, err := p.client.ImageInspect(ctx, image)
	switch {
	case errdefs.IsNotFound(err):
		return p.PreloadImage(ctx, image)
	case err != nil:
		return fmt.Errorf("inspect image %q: %w", image, err)
	default:
		return nil
	}
}

func containerCreateOptions(request compute.CreateRequest) (client.ContainerCreateOptions, error) {
	exposedPorts, portBindings, err := containerPorts(request.Ports)
	if err != nil {
		return client.ContainerCreateOptions{}, err
	}

	return client.ContainerCreateOptions{
		Name:   containerName(request.InstanceID),
		Config: containerConfig(request, exposedPorts),
		HostConfig: &container.HostConfig{
			Resources:    containerResources(request),
			PortBindings: portBindings,
		},
	}, nil
}

func containerConfig(request compute.CreateRequest, exposedPorts network.PortSet) *container.Config {
	config := &container.Config{
		Image:        request.Image,
		Env:          containerEnvironment(request.Environment),
		ExposedPorts: exposedPorts,
		Labels:       map[string]string{instanceIDLabel: request.InstanceID},
	}
	if len(request.Command) > 0 {
		config.Entrypoint = request.Command
		config.Cmd = []string{}
	}
	return config
}

func containerResources(request compute.CreateRequest) container.Resources {
	const (
		nanoCPUsPerCPU = 1_000_000_000
		bytesPerMiB    = 1024 * 1024
	)
	return container.Resources{
		NanoCPUs: int64(request.CPU) * nanoCPUsPerCPU,
		Memory:   int64(request.MemoryMiB) * bytesPerMiB,
	}
}

func containerEnvironment(values map[string]string) []string {
	names := slices.Sorted(maps.Keys(values))
	environment := make([]string, 0, len(names))
	for _, name := range names {
		environment = append(environment, name+"="+values[name])
	}
	return environment
}

func containerPorts(ports []int) (network.PortSet, network.PortMap, error) {
	exposedPorts := make(network.PortSet, len(ports))
	bindings := make(network.PortMap, len(ports))
	for _, number := range ports {
		port, err := network.ParsePort(strconv.Itoa(number) + "/tcp")
		if err != nil {
			return nil, nil, fmt.Errorf("configure container port %d: %w", number, err)
		}
		exposedPorts[port] = struct{}{}
		bindings[port] = []network.PortBinding{{HostIP: netip.MustParseAddr("127.0.0.1")}}
	}
	return exposedPorts, bindings, nil
}

func containerLookupReference(reference compute.InstanceReference) string {
	if reference.ProviderResourceID != "" {
		return reference.ProviderResourceID
	}
	return containerName(reference.InstanceID)
}

func containerName(instanceID string) string {
	return containerNamePrefix + instanceID
}

func verifyInstanceOwnership(observed container.InspectResponse, expectedInstanceID string) error {
	actualInstanceID := observed.Config.Labels[instanceIDLabel]
	if actualInstanceID == expectedInstanceID {
		return nil
	}
	return fmt.Errorf(
		"container %q has instance ownership label %q; expected %q",
		observed.ID,
		actualInstanceID,
		expectedInstanceID,
	)
}

func instanceState(status container.ContainerState) (compute.InstanceState, error) {
	switch status {
	case container.StateCreated, container.StateRestarting:
		return compute.InstanceStarting, nil
	case container.StateRunning:
		return compute.InstanceRunning, nil
	case container.StateExited, container.StateDead:
		return compute.InstanceStopped, nil
	default:
		return "", fmt.Errorf("unsupported Docker container state %q", status)
	}
}
