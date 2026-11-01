package services

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Stackdome/Axernel-Strands/internal/compute/docker"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
)

const supervisorPort = 8080

type ComputeProviderOperationsService interface {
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
	ProvidersStore           stores.ComputeProviderStore
	EnvironmentVersionsStore stores.EnvironmentVersionStore
}

type computeProviderOperationsService struct {
	providersStore           stores.ComputeProviderStore
	environmentVersionsStore stores.EnvironmentVersionStore
}

type computeProviderClient interface {
	compute.Provider
	compute.FileTransfer
	Close() error
}

func NewComputeProviderOperationsService(spec ComputeProviderOperationsServiceSpec) ComputeProviderOperationsService {
	return &computeProviderOperationsService{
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
		Environment: version.Spec.Variables,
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
			Host: provider.Configuration.Docker.Host,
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
