package services

import (
	"context"
	"fmt"
	"io"
	"maps"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/compute/clientpool"
	"github.com/axernel-labs/axernel/internal/compute/docker"
	"github.com/axernel-labs/axernel/internal/compute/modal"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
)

const (
	supervisorPort                     = 8080
	supervisorTokenEnvironmentVariable = "AXERNEL_SUPERVISOR_TOKEN"
)

type ComputeProviderOperationsService interface {
	Upload(ctx context.Context, instance *models.ComputeInstance, file compute.UploadFile) error
	Execute(ctx context.Context, instance *models.ComputeInstance, command compute.Command) (compute.CommandResult, error)
	GetServiceEndpoint(ctx context.Context, instance *models.ComputeInstance, port int) (compute.Endpoint, error)
	Download(
		ctx context.Context,
		instance *models.ComputeInstance,
		sourcePath string,
		destination io.Writer,
	) (int64, error)
	Create(
		ctx context.Context,
		instance *models.ComputeInstance,
		restoreConfig *compute.RestoreConfig,
	) (compute.Instance, error)
	Inspect(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
	Delete(ctx context.Context, instance *models.ComputeInstance) error
	CreateSnapshot(ctx context.Context, instance *models.ComputeInstance) (*compute.Snapshot, error)
	DeleteSnapshot(ctx context.Context, providerID string, snapshot *compute.Snapshot) error
}

type ComputeProviderOperationsServiceSpec struct {
	SessionsStore            stores.SessionStore
	OrganisationResolver     auth.OrganisationResolver
	SecretService            SecretService
	ProvidersStore           stores.ComputeProviderStore
	EnvironmentVersionsStore stores.EnvironmentVersionStore
}

type computeProviderOperationsService struct {
	sessionsStore            stores.SessionStore
	organisationResolver     auth.OrganisationResolver
	secrets                  SecretService
	providersStore           stores.ComputeProviderStore
	environmentVersionsStore stores.EnvironmentVersionStore
	dockerProviders          *clientpool.Pool[docker.ProviderSpec, *docker.Provider]
	modalProviders           *clientpool.Pool[modal.ProviderSpec, *modal.Provider]
}

type computeProviderClient interface {
	compute.Provider
	compute.FileTransfer
	compute.EndpointProvider
	compute.CommandExecutor
}

func NewComputeProviderOperationsService(spec ComputeProviderOperationsServiceSpec) ComputeProviderOperationsService {
	return &computeProviderOperationsService{
		sessionsStore:            spec.SessionsStore,
		organisationResolver:     spec.OrganisationResolver,
		secrets:                  spec.SecretService,
		providersStore:           spec.ProvidersStore,
		environmentVersionsStore: spec.EnvironmentVersionsStore,
		dockerProviders:          clientpool.New(docker.NewProvider),
		modalProviders:           clientpool.New(modal.NewProvider),
	}
}

func (s *computeProviderOperationsService) Create(
	ctx context.Context,
	instance *models.ComputeInstance,
	restoreConfig *compute.RestoreConfig,
) (compute.Instance, error) {
	version, err := s.environmentVersionsStore.Get(ctx, instance.Spec.EnvironmentVersionID)
	if err != nil {
		return compute.Instance{}, err
	}

	environment, err := s.buildInstanceEnvironment(
		ctx,
		instance,
		version.Spec.Variables,
	)
	if err != nil {
		return compute.Instance{}, err
	}

	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.Instance{}, err
	}

	command, err := instanceStartupCommand(instance.Spec.StartupMode)
	if err != nil {
		return compute.Instance{}, err
	}

	return provider.Create(ctx, compute.CreateRequest{
		InstanceID:    instance.ID,
		Image:         version.Spec.Image,
		CPU:           version.Spec.Resources.CPU,
		MemoryMiB:     version.Spec.Resources.MemoryMiB,
		Environment:   environment,
		Command:       command,
		Ports:         []int{supervisorPort},
		MaxLifetime:   instanceMaxLifetime(instance),
		RestoreConfig: restoreConfig,
	})
}

func instanceMaxLifetime(instance *models.ComputeInstance) time.Duration {
	if instance.Spec.MaxLifetimeMinutes == nil {
		return 0
	}
	return time.Duration(*instance.Spec.MaxLifetimeMinutes) * time.Minute
}

func (s *computeProviderOperationsService) Inspect(
	ctx context.Context,
	instance *models.ComputeInstance,
) (compute.Instance, error) {
	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.Instance{}, err
	}
	return provider.Inspect(ctx, providerInstanceReference(instance))
}

func (s *computeProviderOperationsService) Delete(
	ctx context.Context,
	instance *models.ComputeInstance,
) error {
	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return err
	}
	return provider.Delete(ctx, providerInstanceReference(instance))
}

func (s *computeProviderOperationsService) CreateSnapshot(
	ctx context.Context,
	instance *models.ComputeInstance,
) (*compute.Snapshot, error) {
	provider, err := s.snapshotProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return nil, err
	}
	return provider.CreateSnapshot(ctx, providerInstanceReference(instance))
}

func (s *computeProviderOperationsService) DeleteSnapshot(
	ctx context.Context,
	providerID string,
	snapshot *compute.Snapshot,
) error {
	provider, err := s.snapshotProvider(ctx, providerID)
	if err != nil {
		return err
	}
	return provider.DeleteSnapshot(ctx, snapshot)
}

func (s *computeProviderOperationsService) Download(
	ctx context.Context,
	instance *models.ComputeInstance,
	sourcePath string,
	destination io.Writer,
) (int64, error) {
	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return 0, err
	}
	return provider.Download(ctx, providerInstanceReference(instance), sourcePath, destination)
}

func (s *computeProviderOperationsService) snapshotProvider(
	ctx context.Context,
	providerID string,
) (compute.SnapshotProvider, error) {
	provider, err := s.providerClient(ctx, providerID)
	if err != nil {
		return nil, err
	}
	snapshotProvider, ok := provider.(compute.SnapshotProvider)
	if !ok {
		return nil, fmt.Errorf("compute provider %s does not support snapshots", providerID)
	}
	return snapshotProvider, nil
}

func (s *computeProviderOperationsService) providerClient(
	ctx context.Context,
	providerID string,
) (computeProviderClient, error) {
	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, err
	}

	switch provider.Type {
	case models.ComputeProviderDocker:
		client, err := s.dockerProviders.Get(provider.ID, docker.ProviderSpec{
			Host:    provider.Configuration.Docker.Host,
			Network: provider.Configuration.Docker.Network,
		})
		if err != nil {
			return nil, err
		}
		return client, nil
	case models.ComputeProviderModal:
		return s.modalProviderClient(ctx, provider)
	default:
		return nil, fmt.Errorf("compute provider type %q is not implemented", provider.Type)
	}
}

func (s *computeProviderOperationsService) modalProviderClient(
	ctx context.Context,
	provider *models.ComputeProvider,
) (computeProviderClient, error) {
	if provider.CredentialSecretID == nil {
		return nil, apperrors.Internal("Compute provider credentials are missing.", nil)
	}
	credentials, err := s.secrets.ResolveInternalData(ctx, provider.OrgID, *provider.CredentialSecretID)
	if err != nil {
		return nil, err
	}
	client, err := s.modalProviders.Get(provider.ID, modal.ProviderSpec{
		AppName:     provider.Configuration.Modal.AppName,
		Environment: provider.Configuration.Modal.Environment,
		TokenID:     credentials[models.ModalCredentialTokenID],
		TokenSecret: credentials[models.ModalCredentialTokenSecret],
	})
	if err != nil {
		return nil, err
	}
	return client, nil
}

func providerInstanceReference(instance *models.ComputeInstance) compute.InstanceReference {
	return compute.InstanceReference{
		InstanceID:         instance.ID,
		ProviderResourceID: instance.Status.ProviderResourceID,
	}
}

func instanceStartupCommand(
	mode models.ComputeInstanceStartupMode,
) ([]string, error) {
	switch mode {
	case models.ComputeInstanceStartupDefault:
		return nil, nil
	case models.ComputeInstanceStartupWait:
		return []string{"sleep", "infinity"}, nil
	default:
		return nil, fmt.Errorf(
			"unsupported compute instance startup mode %q",
			mode,
		)
	}
}

func (s *computeProviderOperationsService) buildInstanceEnvironment(
	ctx context.Context,
	instance *models.ComputeInstance,
	variables map[string]string,
) (map[string]string, error) {
	environment := make(map[string]string, len(variables)+1)
	maps.Copy(environment, variables)

	reference := instance.Spec.SupervisorToken
	if reference == nil {
		return environment, nil
	}

	token, err := s.resolveSupervisorToken(ctx, instance, reference)
	if err != nil {
		return nil, err
	}

	environment[supervisorTokenEnvironmentVariable] = token
	return environment, nil
}

func (s *computeProviderOperationsService) resolveSupervisorToken(
	ctx context.Context,
	instance *models.ComputeInstance,
	reference *models.SupervisorToken,
) (string, error) {
	session, err := s.sessionsStore.Get(ctx, instance.Spec.SessionID)
	if err != nil {
		return "", err
	}

	organisationID, err := s.organisationResolver.OrganisationID(
		ctx,
		session.ProjectID,
	)
	if err != nil {
		return "", err
	}

	return s.secrets.ResolveInternal(
		ctx,
		&organisationID,
		reference.SecretID,
		reference.SecretKeyName,
	)
}

func (s *computeProviderOperationsService) GetServiceEndpoint(
	ctx context.Context,
	instance *models.ComputeInstance,
	port int,
) (compute.Endpoint, error) {
	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.Endpoint{}, err
	}
	return provider.GetServiceEndpoint(ctx, providerInstanceReference(instance), port)
}

func (s *computeProviderOperationsService) Upload(
	ctx context.Context,
	instance *models.ComputeInstance,
	file compute.UploadFile,
) error {
	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return err
	}
	return provider.Upload(ctx, providerInstanceReference(instance), file)
}

func (s *computeProviderOperationsService) Execute(
	ctx context.Context,
	instance *models.ComputeInstance,
	command compute.Command,
) (compute.CommandResult, error) {
	provider, err := s.providerClient(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.CommandResult{}, err
	}
	return provider.Execute(ctx, providerInstanceReference(instance), command)
}
