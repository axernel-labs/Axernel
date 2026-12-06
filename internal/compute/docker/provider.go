package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/netip"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/containerd/errdefs"
	"github.com/google/uuid"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

const (
	containerNamePrefix = "axernel-"
	instanceIDLabel     = "axernel.instance-id"
)

const writeUploadScript = `
set -eu

parent="$1"
temporary="$2"
directory_umask="$3"

umask "$directory_umask"
mkdir -p -- "$parent"
umask 077
cat > "$temporary"
`

const publishUploadScript = `
set -eu

temporary="$1"
destination="$2"
mode="$3"

chmod "$mode" "$temporary"
mv -fT -- "$temporary" "$destination"
`

type ProviderSpec struct {
	Host    string
	Network string
}

type Provider struct {
	client  *client.Client
	network string
}

var _ compute.Provider = (*Provider)(nil)

var _ compute.FileTransfer = (*Provider)(nil)

var _ compute.CommandExecutor = (*Provider)(nil)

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
		client:  dockerClient,
		network: spec.Network,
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
	containerID := containerLookupReference(reference)
	ownedContainer, err := p.inspectOwnedContainer(ctx, containerID, reference.InstanceID)
	if err != nil {
		return compute.Endpoint{}, err
	}
	if p.network != "" {
		return networkEndpoint(reference.InstanceID, port), nil
	}
	return publishedEndpoint(ownedContainer, port)
}

func networkEndpoint(instanceID string, port int) compute.Endpoint {
	address := net.JoinHostPort(containerName(instanceID), strconv.Itoa(port))
	return compute.Endpoint{URL: "http://" + address}
}

func publishedEndpoint(ownedContainer *container.InspectResponse, port int) (compute.Endpoint, error) {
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

func (p *Provider) Execute(
	ctx context.Context,
	reference compute.InstanceReference,
	command compute.Command,
) (compute.CommandResult, error) {
	containerID := containerLookupReference(reference)
	ownedContainer, err := p.inspectOwnedContainer(ctx, containerID, reference.InstanceID)
	if err != nil {
		return compute.CommandResult{}, err
	}
	return p.executeCommand(ctx, ownedContainer.ID, command)
}

func (p *Provider) Upload(
	ctx context.Context,
	reference compute.InstanceReference,
	file compute.UploadFile,
) error {
	if !path.IsAbs(file.DestinationPath) {
		return fmt.Errorf("upload destination must be an absolute path")
	}

	destination := path.Clean(file.DestinationPath)
	if destination == "/" {
		return fmt.Errorf("upload destination must identify a file")
	}

	parentDestinationDirectory := path.Dir(destination)
	temporaryFilePath := path.Join(parentDestinationDirectory, ".axernel-upload-"+uuid.NewString())

	directoryMode := file.DirectoryMode
	if directoryMode == 0 {
		directoryMode = 0700
	}

	if err := p.writeUploadFile(
		ctx, reference, parentDestinationDirectory, temporaryFilePath, directoryMode, file.Content,
	); err != nil {
		return fmt.Errorf("transfer upload %q: %w", destination, err)
	}
	if err := p.publishUploadFile(ctx, reference, temporaryFilePath, destination, file.Mode); err != nil {
		return fmt.Errorf("publish upload %q: %w", destination, err)
	}
	return nil
}

func (p *Provider) Download(
	ctx context.Context,
	reference compute.InstanceReference,
	sourcePath string,
	destination io.Writer,
) (int64, error) {
	if !path.IsAbs(sourcePath) {
		return 0, fmt.Errorf("download source must be an absolute path")
	}

	containerID := containerLookupReference(reference)
	ownedContainer, err := p.inspectOwnedContainer(ctx, containerID, reference.InstanceID)
	if err != nil {
		return 0, err
	}

	response, err := p.client.CopyFromContainer(ctx, ownedContainer.ID, client.CopyFromContainerOptions{
		SourcePath: sourcePath,
	})
	if err != nil {
		return 0, fmt.Errorf("download file %q: %w", sourcePath, err)
	}
	defer func() {
		_ = response.Content.Close()
	}()

	return copyDownloadedFile(response.Content, destination)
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
	options, err := containerCreateOptions(request, p.network)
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
	containerID string,
	instanceID string,
) (*container.InspectResponse, error) {
	result, err := p.client.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		return nil, fmt.Errorf("inspect container %q: %w", containerID, err)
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

func containerCreateOptions(
	request compute.CreateRequest,
	networkName string,
) (client.ContainerCreateOptions, error) {
	exposedPorts, err := containerExposedPorts(request.Ports)
	if err != nil {
		return client.ContainerCreateOptions{}, err
	}

	return client.ContainerCreateOptions{
		Name:       containerName(request.InstanceID),
		Config:     containerConfig(request, exposedPorts),
		HostConfig: containerHostConfig(request, exposedPorts, networkName),
	}, nil
}

func containerHostConfig(
	request compute.CreateRequest,
	exposedPorts network.PortSet,
	networkName string,
) *container.HostConfig {
	hostConfig := &container.HostConfig{Resources: containerResources(request)}
	// if network name is set, use the network name, otherwise use the loopback port bindings.
	if networkName != "" {
		hostConfig.NetworkMode = container.NetworkMode(networkName)
		return hostConfig
	}
	hostConfig.PortBindings = loopbackPortBindings(exposedPorts)
	return hostConfig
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

func containerExposedPorts(ports []int) (network.PortSet, error) {
	exposedPorts := make(network.PortSet, len(ports))
	for _, number := range ports {
		port, err := network.ParsePort(strconv.Itoa(number) + "/tcp")
		if err != nil {
			return nil, fmt.Errorf("configure container port %d: %w", number, err)
		}
		exposedPorts[port] = struct{}{}
	}
	return exposedPorts, nil
}

func loopbackPortBindings(exposedPorts network.PortSet) network.PortMap {
	bindings := make(network.PortMap, len(exposedPorts))
	for port := range exposedPorts {
		bindings[port] = []network.PortBinding{{HostIP: netip.MustParseAddr("127.0.0.1")}}
	}
	return bindings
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

func (p *Provider) executeCommand(
	ctx context.Context,
	containerID string,
	command compute.Command,
) (compute.CommandResult, error) {
	execution, err := p.client.ExecCreate(ctx, containerID, commandOptions(command))
	if err != nil {
		return compute.CommandResult{}, fmt.Errorf("create command in container %q: %w", containerID, err)
	}

	connection, err := p.client.ExecAttach(ctx, execution.ID, client.ExecAttachOptions{})
	if err != nil {
		return compute.CommandResult{}, fmt.Errorf("start command execution %q: %w", execution.ID, err)
	}
	defer connection.Close()

	if err := transferCommandStreams(ctx, connection, command); err != nil {
		return compute.CommandResult{}, fmt.Errorf("transfer command execution %q streams: %w", execution.ID, err)
	}

	return p.waitForCommandExit(ctx, execution.ID)
}

func commandOptions(command compute.Command) client.ExecCreateOptions {
	return client.ExecCreateOptions{
		Cmd:          command.Args,
		WorkingDir:   command.WorkingDirectory,
		Env:          containerEnvironment(command.Environment),
		AttachStdin:  command.Stdin != nil,
		AttachStdout: true,
		AttachStderr: true,
	}
}

func transferCommandStreams(
	ctx context.Context,
	connection client.ExecAttachResult,
	command compute.Command,
) error {
	inputFinished := make(chan error, 1)
	outputFinished := make(chan error, 1)

	go func() {
		inputFinished <- sendCommandInput(connection, command.Stdin)
	}()

	go func() {
		_, err := stdcopy.StdCopy(
			commandOutput(command.Stdout),
			commandOutput(command.Stderr),
			connection.Reader,
		)
		outputFinished <- err
	}()

	for inputFinished != nil || outputFinished != nil {
		select {
		case <-ctx.Done():
			connection.Close()
			return ctx.Err()
		case err := <-inputFinished:
			if err != nil {
				connection.Close()
				return fmt.Errorf("send command input: %w", err)
			}
			inputFinished = nil
		case err := <-outputFinished:
			connection.Close()
			if err != nil {
				return fmt.Errorf("read command output: %w", err)
			}
			outputFinished = nil
		}
	}
	return nil
}

func sendCommandInput(connection client.ExecAttachResult, input io.Reader) error {
	if input == nil {
		return nil
	}
	if _, err := io.Copy(connection.Conn, input); err != nil {
		return err
	}
	return connection.CloseWrite()
}

func commandOutput(output io.Writer) io.Writer {
	if output == nil {
		return io.Discard
	}
	return output
}

func (p *Provider) waitForCommandExit(ctx context.Context, executionID string) (compute.CommandResult, error) {
	const inspectionInterval = 100 * time.Millisecond

	ticker := time.NewTicker(inspectionInterval)
	defer ticker.Stop()

	for {
		execution, err := p.client.ExecInspect(ctx, executionID, client.ExecInspectOptions{})
		if err != nil {
			return compute.CommandResult{}, fmt.Errorf("inspect command execution %q: %w", executionID, err)
		}
		if !execution.Running {
			return compute.CommandResult{ExitCode: execution.ExitCode}, nil
		}

		select {
		case <-ctx.Done():
			return compute.CommandResult{}, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (p *Provider) writeUploadFile(
	ctx context.Context,
	reference compute.InstanceReference,
	parentDestinationDirectory string,
	temporaryFilePath string,
	directoryMode fs.FileMode,
	content io.Reader,
) error {
	directoryUmask := 0777 &^ directoryMode.Perm()

	return p.executeUploadCommand(ctx, reference, compute.Command{
		Args: []string{
			"sh", "-c", writeUploadScript, "write-upload",
			parentDestinationDirectory,
			temporaryFilePath,
			strconv.FormatUint(uint64(directoryUmask), 8),
		},
		Stdin: content,
	})
}

func (p *Provider) publishUploadFile(
	ctx context.Context,
	reference compute.InstanceReference,
	temporaryFilePath string,
	destination string,
	mode fs.FileMode,
) error {
	return p.executeUploadCommand(ctx, reference, compute.Command{
		Args: []string{
			"sh", "-c", publishUploadScript, "publish-upload",
			temporaryFilePath, destination, strconv.FormatUint(uint64(mode.Perm()), 8),
		},
	})
}

func (p *Provider) executeUploadCommand(
	ctx context.Context,
	reference compute.InstanceReference,
	command compute.Command,
) error {
	var stderr bytes.Buffer
	command.Stderr = &stderr

	result, err := p.Execute(ctx, reference, command)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("upload command exited with code %d: %s", result.ExitCode, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func copyDownloadedFile(archiveContent io.Reader, destination io.Writer) (int64, error) {
	archive := tar.NewReader(archiveContent)

	header, err := archive.Next()
	if err != nil {
		return 0, fmt.Errorf("read downloaded file header: %w", err)
	}
	if !header.FileInfo().Mode().IsRegular() {
		return 0, fmt.Errorf("download source %q must be a regular file", header.Name)
	}

	bytesWritten, err := io.Copy(destination, archive)
	if err != nil {
		return bytesWritten, fmt.Errorf("copy downloaded file %q: %w", header.Name, err)
	}
	return bytesWritten, nil
}
