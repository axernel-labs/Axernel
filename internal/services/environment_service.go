package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
)

type CreateEnvironmentInput struct {
	Name        string
	Description string
	Spec        models.EnvironmentSpec
}

type UpdateEnvironmentInput struct {
	BaseVersion int
	Name        string
	Description string
	Spec        models.EnvironmentSpec
}

type EnvironmentService interface {
	List(ctx context.Context, projectID string, params stores.ListParams) (*stores.PaginatedResult[models.Environment], error)
	Get(ctx context.Context, projectID, environmentID string) (*models.Environment, error)
	ListVersions(
		ctx context.Context,
		projectID string,
		environmentID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.EnvironmentVersion], error)
	GetVersion(ctx context.Context, projectID, environmentID, versionID string) (*models.EnvironmentVersion, error)
	CreateForProject(ctx context.Context, projectID string, input CreateEnvironmentInput) (*models.Environment, error)
	UpdateForProject(
		ctx context.Context,
		projectID string,
		environmentID string,
		input UpdateEnvironmentInput,
	) (*models.Environment, error)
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
	Validator               validator.EnvironmentValidator
	AtomicExecutor          stores.AtomicExecutor
	ImagePreloads           ImagePreloadScheduler
}

type environmentService struct {
	permissions       auth.PermissionService
	environmentsStore stores.EnvironmentStore
	versionsStore     stores.EnvironmentVersionStore
	validator         validator.EnvironmentValidator
	atomicExecutor    stores.AtomicExecutor
	imagePreloads     ImagePreloadScheduler
}

func NewEnvironmentService(spec EnvironmentServiceSpec) EnvironmentService {
	return &environmentService{
		permissions:       spec.PermissionService,
		environmentsStore: spec.EnvironmentStore,
		versionsStore:     spec.EnvironmentVersionStore,
		validator:         spec.Validator,
		atomicExecutor:    spec.AtomicExecutor,
		imagePreloads:     spec.ImagePreloads,
	}
}

func (s *environmentService) List(
	ctx context.Context,
	projectID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.Environment], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceEnvironments)
	if err != nil {
		return nil, err
	}

	return s.environmentsStore.ListAvailableForProject(ctx, projectID, access, params)
}

func (s *environmentService) Get(
	ctx context.Context,
	projectID string,
	environmentID string,
) (*models.Environment, error) {
	environment, err := s.environmentsStore.Get(ctx, environmentID)
	if err != nil {
		return nil, err
	}

	if !environment.IsPlatform() && *environment.ProjectID != projectID {
		return nil, apperrors.NotFound("Environment not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		environment.ID,
		auth.EnvironmentRead,
	); err != nil {
		return nil, err
	}

	return environment, nil
}

func (s *environmentService) ListVersions(
	ctx context.Context,
	projectID string,
	environmentID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.EnvironmentVersion], error) {
	environment, err := s.Get(ctx, projectID, environmentID)
	if err != nil {
		return nil, err
	}

	return s.versionsStore.ListForEnvironment(ctx, environment.ID, params)
}

func (s *environmentService) GetVersion(
	ctx context.Context,
	projectID string,
	environmentID string,
	versionID string,
) (*models.EnvironmentVersion, error) {
	environment, err := s.Get(ctx, projectID, environmentID)
	if err != nil {
		return nil, err
	}

	version, err := s.versionsStore.Get(ctx, versionID)
	if err != nil {
		return nil, err
	}

	if version.EnvironmentID != environment.ID {
		return nil, apperrors.NotFound("Environment version not found.")
	}

	return version, nil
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
		"",
		auth.EnvironmentCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, &projectID, input)
}

func (s *environmentService) UpdateForProject(
	ctx context.Context,
	projectID string,
	environmentID string,
	input UpdateEnvironmentInput,
) (*models.Environment, error) {
	if err := s.validator.Validate(input.Name, input.Spec); err != nil {
		return nil, err
	}

	var environment *models.Environment
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.environmentsStore.GetForUpdate(txCtx, environmentID)
		if err != nil {
			return err
		}

		if !current.IsPlatform() && *current.ProjectID != projectID {
			return apperrors.NotFound("Environment not found.")
		}

		if err := s.permissions.Check(
			txCtx,
			auth.ProjectScope(projectID),
			current.ID,
			auth.EnvironmentWrite,
		); err != nil {
			return err
		}

		switch {
		case current.IsPlatform():
			return apperrors.Forbidden("Platform environments are managed by the operator.")
		case current.CurrentVersion.Version != input.BaseVersion:
			return apperrors.Conflict("environment", current.ID)
		}

		if err := s.environmentsStore.UpdateNameAndDescription(
			txCtx, current.ID, input.Name, input.Description,
		); err != nil {
			return err
		}

		if environmentSpecMatches(current.CurrentVersion, input.Spec) {
			environment, err = s.environmentsStore.Get(txCtx, current.ID)
			return err
		}

		environment, err = s.publishEnvironmentVersion(txCtx, current, input.Spec)
		return err
	})
	if err != nil {
		return nil, err
	}

	return environment, nil
}

func (s *environmentService) CreateForPlatform(
	ctx context.Context,
	input CreateEnvironmentInput,
) (*models.Environment, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	return s.create(ctx, nil, input)
}

func (s *environmentService) create(
	ctx context.Context,
	projectID *string,
	input CreateEnvironmentInput,
) (*models.Environment, error) {
	if err := s.validator.Validate(input.Name, input.Spec); err != nil {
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
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	if err := s.validator.Validate(input.Name, input.Spec); err != nil {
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
