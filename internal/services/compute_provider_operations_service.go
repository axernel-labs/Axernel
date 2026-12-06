package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/compute/docker"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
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
	Create(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
	Inspect(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
	Delete(ctx context.Context, instance *models.ComputeInstance) error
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
}

type computeProviderClient interface {
	compute.Provider
	compute.FileTransfer
	compute.EndpointProvider
	compute.CommandExecutor
	Close() error
}

func NewComputeProviderOperationsService(spec ComputeProviderOperationsServiceSpec) ComputeProviderOperationsService {
	return &computeProviderOperationsService{
		sessionsStore:            spec.SessionsStore,
		organisationResolver:     spec.OrganisationResolver,
		secrets:                  spec.SecretService,
		providersStore:           spec.ProvidersStore,
		environmentVersionsStore: spec.EnvironmentVersionsStore,
	}
}

func (s *computeProviderOperationsService) Create(
	ctx context.Context,
	instance *models.ComputeInstance,
) (providerInstance compute.Instance, operationErr error) {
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

	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.Instance{}, err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	command, err := instanceStartupCommand(instance.Spec.StartupMode)
	if err != nil {
		return compute.Instance{}, err
	}

	return provider.Create(ctx, compute.CreateRequest{
		InstanceID:  instance.ID,
		Image:       version.Spec.Image,
		CPU:         version.Spec.Resources.CPU,
		MemoryMiB:   version.Spec.Resources.MemoryMiB,
		Environment: environment,
		Command:     command,
		Ports:       []int{supervisorPort},
	})
}

func (s *computeProviderOperationsService) Inspect(
	ctx context.Context,
	instance *models.ComputeInstance,
) (providerInstance compute.Instance, operationErr error) {
	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.Instance{}, err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	return provider.Inspect(ctx, providerInstanceReference(instance))
}

func (s *computeProviderOperationsService) Delete(
	ctx context.Context,
	instance *models.ComputeInstance,
) (operationErr error) {
	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	return provider.Delete(ctx, providerInstanceReference(instance))
}

func (s *computeProviderOperationsService) Download(
	ctx context.Context,
	instance *models.ComputeInstance,
	sourcePath string,
	destination io.Writer,
) (bytesWritten int64, operationErr error) {
	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return 0, err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	return provider.Download(ctx, providerInstanceReference(instance), sourcePath, destination)
}

func (s *computeProviderOperationsService) openProvider(
	ctx context.Context,
	providerID string,
) (computeProviderClient, error) {
	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, err
	}

	switch provider.Type {
	case models.ComputeProviderDocker:
		return docker.NewProvider(docker.ProviderSpec{
			Host:    provider.Configuration.Docker.Host,
			Network: provider.Configuration.Docker.Network,
		})
	default:
		return nil, fmt.Errorf("compute provider type %q is not implemented", provider.Type)
	}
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
) (endpoint compute.Endpoint, operationErr error) {
	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.Endpoint{}, err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	return provider.GetServiceEndpoint(ctx, providerInstanceReference(instance), port)
}

func (s *computeProviderOperationsService) Upload(
	ctx context.Context,
	instance *models.ComputeInstance,
	file compute.UploadFile,
) (operationErr error) {
	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	return provider.Upload(ctx, providerInstanceReference(instance), file)
}

func (s *computeProviderOperationsService) Execute(
	ctx context.Context,
	instance *models.ComputeInstance,
	command compute.Command,
) (result compute.CommandResult, operationErr error) {
	provider, err := s.openProvider(ctx, instance.Spec.ProviderID)
	if err != nil {
		return compute.CommandResult{}, err
	}
	defer func() {
		operationErr = errors.Join(operationErr, provider.Close())
	}()

	return provider.Execute(ctx, providerInstanceReference(instance), command)
}
