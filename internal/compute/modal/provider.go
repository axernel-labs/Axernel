package modal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
	sdk "github.com/modal-labs/modal-client/go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	instanceIDTag   = "axernel-instance-id"
	clearEntrypoint = "ENTRYPOINT []"
)

var _ compute.Provider = (*Provider)(nil)
var _ compute.ImagePreloader = (*Provider)(nil)

type ProviderSpec struct {
	AppName     string
	Environment string
	TokenID     string
	TokenSecret string
}

type Provider struct {
	client  *sdk.Client
	appName string
}

func NewProvider(spec ProviderSpec) (*Provider, error) {
	client, err := sdk.NewClientWithOptions(&sdk.ClientParams{
		TokenID:     spec.TokenID,
		TokenSecret: spec.TokenSecret,
		Environment: spec.Environment,
	})
	if err != nil {
		return nil, fmt.Errorf("create Modal client: %w", err)
	}
	return &Provider{client: client, appName: spec.AppName}, nil
}

func (p *Provider) Close() error {
	p.client.Close()
	return nil
}

func (p *Provider) Create(ctx context.Context, request compute.CreateRequest) (compute.Instance, error) {
	sandbox, err := p.findRunning(ctx, request.InstanceID)
	if isNotFound(err) {
		sandbox, err = p.createSandbox(ctx, request)
	}
	if err != nil {
		return compute.Instance{}, err
	}
	return runningInstance(sandbox), nil
}

func (p *Provider) Inspect(ctx context.Context, reference compute.InstanceReference) (compute.Instance, error) {
	sandbox, err := p.findRunning(ctx, reference.InstanceID)
	switch {
	case isNotFound(err):
		return compute.Instance{State: compute.InstanceAbsent}, nil
	case err != nil:
		return compute.Instance{}, err
	default:
		return runningInstance(sandbox), nil
	}
}

func (p *Provider) Delete(ctx context.Context, reference compute.InstanceReference) error {
	sandbox, err := p.findRunning(ctx, reference.InstanceID)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := sandbox.Terminate(ctx, nil); err != nil && !isNotFound(err) {
		return fmt.Errorf("terminate Modal sandbox %s: %w", sandbox.SandboxID, err)
	}
	return nil
}

func (p *Provider) PreloadImage(ctx context.Context, image string) error {
	app, err := p.app(ctx)
	if err != nil {
		return err
	}
	if _, err := p.client.Images.FromRegistry(image, nil).Build(ctx, app, nil); err != nil {
		return fmt.Errorf("build Modal image %q: %w", image, err)
	}
	return nil
}

// Identity returns the ID of the Modal environment these credentials reach. It creates nothing in Modal.
func (p *Provider) Identity(ctx context.Context) (string, error) {
	environment, err := p.client.Environments.FromContext(ctx)
	switch {
	case isNotFound(err):
		return "", fmt.Errorf("look up Modal environment: %w: %w", compute.ErrIdentityNotFound, err)
	case isCredentialsRefused(err):
		return "", fmt.Errorf("look up Modal environment: %w: %w", compute.ErrCredentialsRefused, err)
	case err != nil:
		return "", fmt.Errorf("look up Modal environment: %w", err)
	case environment.EnvironmentID == "":
		return "", errors.New("look up Modal environment: Modal returned no environment ID")
	default:
		return environment.EnvironmentID, nil
	}
}

func (p *Provider) VerifyAccess(ctx context.Context) error {
	_, err := p.client.Apps.FromName(ctx, p.appName, nil)
	switch {
	case err == nil:
		return nil
	case isNotFound(err):
		return fmt.Errorf("look up Modal app %q: %w: %w", p.appName, compute.ErrAppNotFound, err)
	case isCredentialsRefused(err):
		return fmt.Errorf("look up Modal app %q: %w: %w", p.appName, compute.ErrCredentialsRefused, err)
	default:
		return fmt.Errorf("look up Modal app %q: %w", p.appName, err)
	}
}

func (p *Provider) createSandbox(ctx context.Context, request compute.CreateRequest) (*sdk.Sandbox, error) {
	app, err := p.app(ctx)
	if err != nil {
		return nil, err
	}

	image, err := p.resolveImage(ctx, app, request)
	if err != nil {
		return nil, err
	}

	sandbox, err := p.client.Sandboxes.Create(ctx, app, image, &sdk.SandboxCreateParams{
		Name:           request.InstanceID,
		Tags:           map[string]string{instanceIDTag: request.InstanceID},
		Env:            request.Environment,
		Command:        request.Command,
		CPU:            float64(request.CPU),
		CPULimit:       float64(request.CPU),
		MemoryMiB:      int(request.MemoryMiB),
		MemoryLimitMiB: int(request.MemoryMiB),
		Timeout:        lifetimeOrModalMaximum(request.MaxLifetime),
	})
	if isAlreadyExists(err) {
		return p.findRunning(ctx, request.InstanceID)
	}
	if err != nil {
		return nil, fmt.Errorf("create Modal sandbox for instance %s: %w", request.InstanceID, err)
	}
	return sandbox, nil
}

func (p *Provider) app(ctx context.Context) (*sdk.App, error) {
	app, err := p.client.Apps.FromName(ctx, p.appName, &sdk.AppFromNameParams{CreateIfMissing: true})
	if err != nil {
		return nil, fmt.Errorf("look up Modal app %q: %w", p.appName, err)
	}
	return app, nil
}

func (p *Provider) resolveImage(ctx context.Context, app *sdk.App, request compute.CreateRequest) (*sdk.Image, error) {
	if request.RestoreConfig == nil {
		return p.buildImage(ctx, app, request)
	}

	config := request.RestoreConfig.Modal
	if config == nil || config.SnapshotID == "" {
		return nil, fmt.Errorf("invalid Modal restore configuration")
	}

	image, err := p.client.Images.FromID(ctx, config.SnapshotID, nil)
	if isNotFound(err) {
		return nil, fmt.Errorf("%w: %s", compute.ErrSnapshotNotFound, config.SnapshotID)
	}
	if err != nil {
		return nil, fmt.Errorf("load Modal snapshot %s: %w", config.SnapshotID, err)
	}
	return image, nil
}

func (p *Provider) buildImage(ctx context.Context, app *sdk.App, request compute.CreateRequest) (*sdk.Image, error) {
	image := p.client.Images.FromRegistry(request.Image, nil)
	if len(request.Command) > 0 {
		image = image.DockerfileCommands([]string{clearEntrypoint}, nil)
	}
	built, err := image.Build(ctx, app, nil)
	if err != nil {
		return nil, fmt.Errorf("build Modal image %q: %w", request.Image, err)
	}
	return built, nil
}

func (p *Provider) findRunning(ctx context.Context, instanceID string) (*sdk.Sandbox, error) {
	sandbox, err := p.client.Sandboxes.FromName(ctx, p.appName, instanceID, nil)
	if err != nil {
		return nil, fmt.Errorf("look up Modal sandbox for instance %s: %w", instanceID, err)
	}
	return sandbox, nil
}

func (p *Provider) sandboxByID(ctx context.Context, reference compute.InstanceReference) (*sdk.Sandbox, error) {
	sandbox, err := p.client.Sandboxes.FromID(ctx, reference.ProviderResourceID, nil)
	if err != nil {
		return nil, fmt.Errorf("open Modal sandbox %s: %w", reference.ProviderResourceID, err)
	}
	return sandbox, nil
}

func runningInstance(sandbox *sdk.Sandbox) compute.Instance {
	return compute.Instance{ProviderResourceID: sandbox.SandboxID, State: compute.InstanceRunning}
}

func lifetimeOrModalMaximum(maxLifetime time.Duration) time.Duration {
	if maxLifetime == 0 {
		return models.ModalMaxLifetimeMinutes * time.Minute
	}
	return maxLifetime
}

func isNotFound(err error) bool {
	var notFound sdk.NotFoundError
	return errors.As(err, &notFound) || status.Code(err) == codes.NotFound
}

func isCredentialsRefused(err error) bool {
	code := status.Code(err)
	return code == codes.Unauthenticated || code == codes.PermissionDenied
}

func isAlreadyExists(err error) bool {
	var alreadyExists sdk.AlreadyExistsError
	return errors.As(err, &alreadyExists)
}
