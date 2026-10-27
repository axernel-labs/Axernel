package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
)

type CreateEnvironmentInput struct {
	Name        string
	Description string
	Spec        models.EnvironmentSpec
}

type EnvironmentService interface {
	CreateForProject(ctx context.Context, projectID string, input CreateEnvironmentInput) (*models.Environment, error)
	CreateForPlatform(ctx context.Context, input CreateEnvironmentInput) (*models.Environment, error)
	UpsertForPlatform(ctx context.Context, input CreateEnvironmentInput) (*models.Environment, error)
}

type ImagePreloadScheduler interface {
	ScheduleForEnvironment(ctx context.Context, environmentID string) error
}

type EnvironmentServiceSpec struct {
	PermissionService       auth.PermissionService
	EnvironmentStore        stores.EnvironmentStore
	EnvironmentVersionStore stores.EnvironmentVersionStore
	AtomicExecutor          stores.AtomicExecutor
	ImagePreloads           ImagePreloadScheduler
}

type environmentService struct {
	permissions       auth.PermissionService
	environmentsStore stores.EnvironmentStore
	versionsStore     stores.EnvironmentVersionStore
	atomicExecutor    stores.AtomicExecutor
	imagePreloads     ImagePreloadScheduler
}

func NewEnvironmentService(spec EnvironmentServiceSpec) EnvironmentService {
	return &environmentService{
		permissions:       spec.PermissionService,
		environmentsStore: spec.EnvironmentStore,
		versionsStore:     spec.EnvironmentVersionStore,
		atomicExecutor:    spec.AtomicExecutor,
		imagePreloads:     spec.ImagePreloads,
	}
}

func (s *environmentService) CreateForProject(
	ctx context.Context,
	projectID string,
	input CreateEnvironmentInput,
) (*models.Environment, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceEnvironments,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, &projectID, input)
}

func (s *environmentService) CreateForPlatform(
	ctx context.Context,
	input CreateEnvironmentInput,
) (*models.Environment, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceEnvironments,
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, nil, input)
}

func (s *environmentService) create(
	ctx context.Context,
	projectID *string,
	input CreateEnvironmentInput,
) (*models.Environment, error) {
	if err := validateEnvironment(input); err != nil {
		return nil, err
	}

	var environment *models.Environment
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		created, err := s.environmentsStore.Create(txCtx, &models.Environment{
			ProjectID:   projectID,
			Name:        input.Name,
			Description: input.Description,
		})
		if err != nil {
			return err
		}

		version, err := s.versionsStore.Create(txCtx, &models.EnvironmentVersion{
			EnvironmentID: created.ID,
			Version:       1,
			Spec:          input.Spec,
		})
		if err != nil {
			return err
		}
		if err := s.environmentsStore.SetCurrentVersion(txCtx, created.ID, version.ID); err != nil {
			return err
		}

		if err := s.imagePreloads.ScheduleForEnvironment(txCtx, created.ID); err != nil {
			return err
		}

		environment, err = s.environmentsStore.Get(txCtx, created.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return environment, nil
}

func (s *environmentService) UpsertForPlatform(
	ctx context.Context,
	input CreateEnvironmentInput,
) (*models.Environment, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceEnvironments,
		auth.ActionWrite,
	); err != nil {
		return nil, err
	}

	if err := validateEnvironment(input); err != nil {
		return nil, err
	}

	var environment *models.Environment
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		environment, err = s.environmentsStore.UpsertPlatform(txCtx, input.Name, input.Description)
		if err != nil {
			return err
		}

		if environmentSpecMatches(environment.CurrentVersion, input.Spec) {
			return nil
		}

		environment, err = s.publishEnvironmentVersion(txCtx, environment, input.Spec)
		return err
	})
	if err != nil {
		return nil, err
	}

	return environment, nil
}

func environmentSpecMatches(currentVersion *models.EnvironmentVersion, spec models.EnvironmentSpec) bool {
	return currentVersion != nil && apiequality.Semantic.DeepEqual(currentVersion.Spec, spec)
}

func (s *environmentService) publishEnvironmentVersion(
	ctx context.Context,
	environment *models.Environment,
	spec models.EnvironmentSpec,
) (*models.Environment, error) {
	versionNumber := 1
	if environment.CurrentVersion != nil {
		versionNumber = environment.CurrentVersion.Version + 1
	}

	version, err := s.versionsStore.Create(ctx, &models.EnvironmentVersion{
		EnvironmentID: environment.ID,
		Version:       versionNumber,
		Spec:          spec,
	})
	if err != nil {
		return nil, err
	}

	if err := s.environmentsStore.SetCurrentVersion(ctx, environment.ID, version.ID); err != nil {
		return nil, err
	}

	if err := s.imagePreloads.ScheduleForEnvironment(ctx, environment.ID); err != nil {
		return nil, err
	}

	return s.environmentsStore.Get(ctx, environment.ID)
}

func validateEnvironment(input CreateEnvironmentInput) error {
	switch {
	case strings.TrimSpace(input.Name) == "":
		return apperrors.InvalidRequest("Environment name is required.")
	case strings.TrimSpace(input.Spec.Image) == "":
		return apperrors.InvalidRequest("Environment image is required.")
	case input.Spec.Resources.CPU <= 0:
		return apperrors.InvalidRequest("Environment CPU must be greater than zero.")
	case input.Spec.Resources.MemoryMiB <= 0:
		return apperrors.InvalidRequest("Environment memory must be greater than zero.")
	default:
		return nil
	}
}
