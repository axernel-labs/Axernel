package services

import (
	"context"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type CreateConfiguredModelParams struct {
	ProviderID string
	ModelID    string
	Name       string
	Spec       models.ConfiguredModelSpec
}

type ConfiguredModelService interface {
	ListForOrganisation(ctx context.Context, orgID string, params stores.ListParams) (*stores.PaginatedResult[models.ConfiguredModel], error)
	ListForPlatform(ctx context.Context, params stores.ListParams) (*stores.PaginatedResult[models.ConfiguredModel], error)
	CreateForOrganisation(ctx context.Context, orgID string, params CreateConfiguredModelParams) (*models.ConfiguredModel, error)
	CreateForPlatform(ctx context.Context, params CreateConfiguredModelParams) (*models.ConfiguredModel, error)
	GetForOrganisation(ctx context.Context, orgID, id string) (*models.ConfiguredModel, error)
	GetForPlatform(ctx context.Context, id string) (*models.ConfiguredModel, error)
}

type ConfiguredModelServiceSpec struct {
	ConfiguredModelStore stores.ConfiguredModelStore
	ModelProviderStore   stores.ModelProviderStore
}

type configuredModelService struct {
	modelsStore    stores.ConfiguredModelStore
	providersStore stores.ModelProviderStore
}

func NewConfiguredModelService(spec ConfiguredModelServiceSpec) ConfiguredModelService {
	return &configuredModelService{
		modelsStore:    spec.ConfiguredModelStore,
		providersStore: spec.ModelProviderStore,
	}
}

func (s *configuredModelService) CreateForOrganisation(ctx context.Context, orgID string, params CreateConfiguredModelParams) (*models.ConfiguredModel, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Organisation ID is required.",
		}
	}
	return s.create(ctx, &orgID, params)
}

func (s *configuredModelService) CreateForPlatform(ctx context.Context, params CreateConfiguredModelParams) (*models.ConfiguredModel, error) {
	return s.create(ctx, nil, params)
}

func (s *configuredModelService) create(ctx context.Context, orgID *string, params CreateConfiguredModelParams) (*models.ConfiguredModel, error) {
	if err := validateConfiguredModel(params); err != nil {
		return nil, err
	}

	provider, err := s.providersStore.Get(ctx, params.ProviderID)
	if err != nil {
		return nil, err
	}
	if !providerBelongsToOwner(provider, orgID) {
		return nil, apperrors.NotFound("Model provider not found.")
	}

	model := &models.ConfiguredModel{
		ProviderID: provider.ID,
		ModelID:    params.ModelID,
		Name:       params.Name,
		Spec:       params.Spec,
	}

	if err := s.modelsStore.Create(ctx, model); err != nil {
		return nil, err
	}
	return model, nil
}

func (s *configuredModelService) GetForOrganisation(ctx context.Context, orgID, id string) (*models.ConfiguredModel, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Organisation ID is required.",
		}
	}
	return s.get(ctx, &orgID, id)
}

func (s *configuredModelService) GetForPlatform(ctx context.Context, id string) (*models.ConfiguredModel, error) {
	return s.get(ctx, nil, id)
}

func (s *configuredModelService) get(ctx context.Context, orgID *string, id string) (*models.ConfiguredModel, error) {
	model, err := s.modelsStore.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	provider, err := s.providersStore.Get(ctx, model.ProviderID)
	if err != nil {
		return nil, err
	}
	if !providerBelongsToOwner(provider, orgID) {
		return nil, apperrors.NotFound("Configured model not found.")
	}
	return model, nil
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

func (s *configuredModelService) ListForOrganisation(ctx context.Context, orgID string, params stores.ListParams) (*stores.PaginatedResult[models.ConfiguredModel], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Organisation ID is required.",
		}
	}
	return s.modelsStore.List(ctx, &orgID, params)
}

func (s *configuredModelService) ListForPlatform(ctx context.Context, params stores.ListParams) (*stores.PaginatedResult[models.ConfiguredModel], error) {
	return s.modelsStore.List(ctx, nil, params)
}
