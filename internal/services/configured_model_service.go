package services

import (
	"context"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
)

type CreateConfiguredModelParams struct {
	ProviderID string
	ModelID    string
	Name       string
	Spec       models.ConfiguredModelSpec
}

type ConfiguredModelService interface {
	ListForOrganisation(
		ctx context.Context,
		orgID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.ConfiguredModel], error)
	ListForPlatform(ctx context.Context, params stores.ListParams) (*stores.PaginatedResult[models.ConfiguredModel], error)
	CreateForOrganisation(ctx context.Context, orgID string, params CreateConfiguredModelParams) (*models.ConfiguredModel, error)
	CreateForPlatform(ctx context.Context, params CreateConfiguredModelParams) (*models.ConfiguredModel, error)
	UpsertForPlatform(ctx context.Context, params CreateConfiguredModelParams) (*models.ConfiguredModel, error)
	GetForOrganisation(ctx context.Context, orgID, id string) (*models.ConfiguredModel, error)
	GetForPlatform(ctx context.Context, id string) (*models.ConfiguredModel, error)
	RetireForOrganisation(ctx context.Context, orgID, modelID string) error
}

type ConfiguredModelServiceSpec struct {
	PermissionService    auth.PermissionService
	ConfiguredModelStore stores.ConfiguredModelStore
	ModelProviderStore   stores.ModelProviderStore
	AtomicExecutor       stores.AtomicExecutor
	RunStore             stores.RunStore
}

type configuredModelService struct {
	permissions    auth.PermissionService
	modelsStore    stores.ConfiguredModelStore
	providersStore stores.ModelProviderStore
	atomicExecutor stores.AtomicExecutor
	runs           stores.RunStore
}

func NewConfiguredModelService(spec ConfiguredModelServiceSpec) ConfiguredModelService {
	return &configuredModelService{
		permissions:    spec.PermissionService,
		modelsStore:    spec.ConfiguredModelStore,
		providersStore: spec.ModelProviderStore,
		atomicExecutor: spec.AtomicExecutor,
		runs:           spec.RunStore,
	}
}

func (s *configuredModelService) CreateForOrganisation(
	ctx context.Context,
	orgID string,
	params CreateConfiguredModelParams,
) (*models.ConfiguredModel, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		"",
		auth.ConfiguredModelCreate,
	); err != nil {
		return nil, err
	}

	if err := validateConfiguredModel(params); err != nil {
		return nil, err
	}
	provider, err := s.providersStore.Get(ctx, params.ProviderID)
	if err != nil {
		return nil, err
	}
	if err := checkOrganisationCanWriteProvider(provider, orgID); err != nil {
		return nil, err
	}
	return s.create(ctx, provider, params)
}

func (s *configuredModelService) CreateForPlatform(
	ctx context.Context,
	params CreateConfiguredModelParams,
) (*models.ConfiguredModel, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	if err := validateConfiguredModel(params); err != nil {
		return nil, err
	}
	provider, err := s.providersStore.Get(ctx, params.ProviderID)
	if err != nil {
		return nil, err
	}
	if err := checkPlatformCanManageProvider(provider); err != nil {
		return nil, err
	}
	return s.create(ctx, provider, params)
}

func (s *configuredModelService) UpsertForPlatform(
	ctx context.Context,
	params CreateConfiguredModelParams,
) (*models.ConfiguredModel, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}
	if err := validateConfiguredModel(params); err != nil {
		return nil, err
	}

	provider, err := s.providersStore.Get(ctx, params.ProviderID)
	if err != nil {
		return nil, err
	}
	if err := checkPlatformCanManageProvider(provider); err != nil {
		return nil, err
	}

	existing, err := s.modelsStore.GetByProviderAndName(ctx, provider.ID, params.Name)
	switch {
	case apperrors.IsNotFound(err):
		model := &models.ConfiguredModel{
			ProviderID: provider.ID,
			ModelID:    params.ModelID,
			Name:       params.Name,
			Spec:       params.Spec,
		}
		if err := s.modelsStore.Create(ctx, model); err != nil {
			return nil, err
		}
		model.Provider = provider

		return model, nil
	case err != nil:
		return nil, err
	default:
		return s.updateSeededModel(ctx, existing, params)
	}
}

func (s *configuredModelService) updateSeededModel(
	ctx context.Context,
	model *models.ConfiguredModel,
	params CreateConfiguredModelParams,
) (*models.ConfiguredModel, error) {
	switch {
	case model.ModelID != params.ModelID:
		return nil, apperrors.InvalidRequest(
			"Seeded model ID differs. Use a new configured-model name.",
		)
	case apiequality.Semantic.DeepEqual(model.Spec, params.Spec):
		return model, nil
	default:
		model.Spec = params.Spec
		if err := s.modelsStore.UpdateSpec(ctx, model); err != nil {
			return nil, err
		}

		return model, nil
	}
}

func (s *configuredModelService) create(
	ctx context.Context,
	provider *models.ModelProvider,
	params CreateConfiguredModelParams,
) (*models.ConfiguredModel, error) {
	model := &models.ConfiguredModel{
		ProviderID: provider.ID,
		ModelID:    params.ModelID,
		Name:       params.Name,
		Spec:       params.Spec,
	}

	if err := s.modelsStore.Create(ctx, model); err != nil {
		return nil, err
	}
	model.Provider = provider
	return model, nil
}

func (s *configuredModelService) GetForOrganisation(
	ctx context.Context,
	orgID, id string,
) (*models.ConfiguredModel, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	model, err := s.modelsStore.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOrganisationCanReadModel(model, orgID); err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		model.ID,
		auth.ConfiguredModelRead,
	); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *configuredModelService) GetForPlatform(ctx context.Context, id string) (*models.ConfiguredModel, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	model, err := s.modelsStore.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkPlatformCanReadModel(model); err != nil {
		return nil, err
	}
	return model, nil
}

func (s *configuredModelService) ListForOrganisation(
	ctx context.Context,
	orgID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ConfiguredModel], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.OrganisationScope(orgID), auth.ResourceConfiguredModels)
	if err != nil {
		return nil, err
	}
	return s.modelsStore.List(ctx, &orgID, access, params)
}

func (s *configuredModelService) ListForPlatform(
	ctx context.Context,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ConfiguredModel], error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}
	return s.modelsStore.List(ctx, nil, auth.ResourceAccess{All: true}, params)
}

func (s *configuredModelService) RetireForOrganisation(ctx context.Context, orgID, modelID string) error {
	if strings.TrimSpace(orgID) == "" {
		return apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		modelID,
		auth.ConfiguredModelDelete,
	); err != nil {
		return err
	}

	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.modelsStore.GetForUpdate(txCtx, modelID)
		if err != nil {
			return err
		}

		alreadyRetired := locked.Provider.IsOwnedByOrganisation(orgID) && locked.IsRetired()
		if alreadyRetired {
			return nil
		}
		if err := checkOrganisationCanWriteModel(locked, orgID); err != nil {
			return err
		}

		inUse, err := s.runs.HasUnfinishedRunUsingConfiguredModel(txCtx, locked.ID)
		if err != nil {
			return err
		}
		if inUse {
			return apperrors.ConfiguredModelInUse(locked.ID)
		}

		return s.modelsStore.UpdateDeletionTimestamp(txCtx, locked.ID, time.Now().UTC())
	})
}

func validateConfiguredModel(params CreateConfiguredModelParams) error {
	var message string

	switch {
	case strings.TrimSpace(params.ProviderID) == "":
		message = "Model provider ID is required."
	case strings.TrimSpace(params.ModelID) == "":
		message = "Upstream model ID is required."
	case strings.TrimSpace(params.Name) == "":
		message = "Configured model name is required."
	case params.Spec.ContextWindowLimit <= 0:
		message = "Context window limit must be positive."
	}

	if message != "" {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: message,
		}
	}

	return validateModelOutputLimits(params.Spec)
}

func validateModelOutputLimits(spec models.ConfiguredModelSpec) error {
	var message string

	switch {
	case spec.MaxOutputTokens != nil && *spec.MaxOutputTokens <= 0:
		message = "Maximum output tokens must be positive."
	case spec.MaxOutputTokens != nil &&
		*spec.MaxOutputTokens > spec.ContextWindowLimit:
		message = "Maximum output tokens cannot exceed the context window."
	case spec.DefaultMaxOutputTokens != nil && *spec.DefaultMaxOutputTokens <= 0:
		message = "Default maximum output tokens must be positive."
	case spec.DefaultMaxOutputTokens != nil &&
		*spec.DefaultMaxOutputTokens > spec.ContextWindowLimit:
		message = "Default maximum output tokens cannot exceed the context window."
	case spec.DefaultMaxOutputTokens != nil && spec.MaxOutputTokens != nil &&
		*spec.DefaultMaxOutputTokens > *spec.MaxOutputTokens:
		message = "Default maximum output tokens cannot exceed the model maximum."
	}

	if message != "" {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: message,
		}
	}
	return nil
}

func checkOrganisationCanReadModel(model *models.ConfiguredModel, orgID string) error {
	if !model.IsUsable() || !model.Provider.IsVisibleToOrganisation(orgID) {
		return apperrors.NotFound("Configured model not found.")
	}
	return nil
}

func checkPlatformCanReadModel(model *models.ConfiguredModel) error {
	if !model.IsUsable() || !model.IsPlatformManaged() {
		return apperrors.NotFound("Configured model not found.")
	}
	return nil
}

func checkOrganisationCanWriteModel(model *models.ConfiguredModel, orgID string) error {
	switch {
	case !model.IsUsable():
		return apperrors.NotFound("Configured model not found.")
	case model.Provider.IsOwnedByOrganisation(orgID):
		return nil
	case model.IsPlatformManaged():
		return apperrors.Forbidden("Platform configured models are managed by the operator.")
	default:
		return apperrors.NotFound("Configured model not found.")
	}
}

func checkModelUsable(model *models.ConfiguredModel) error {
	switch {
	case model.Provider.IsRetired():
		return apperrors.ModelProviderRetired(model.ProviderID)
	case model.IsRetired():
		return apperrors.ConfiguredModelRetired(model.ID)
	default:
		return nil
	}
}
