package services

import (
	"context"
	"net/url"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type CreateModelProviderParams struct {
	Name        string
	APIFormat   models.ModelAPIFormat
	BaseURL     string
	Credentials models.SecretData
}

type ModelProviderService interface {
	CreateForOrganisation(ctx context.Context, orgID string, params CreateModelProviderParams) (*models.ModelProvider, error)
	CreateForPlatform(ctx context.Context, params CreateModelProviderParams) (*models.ModelProvider, error)
}

type ModelProviderServiceSpec struct {
	ModelProviderStore stores.ModelProviderStore
	SecretService      SecretService
	AtomicExecutor     stores.AtomicExecutor
}

type modelProviderService struct {
	providers      stores.ModelProviderStore
	secrets        SecretService
	atomicExecutor stores.AtomicExecutor
}

func NewModelProviderService(spec ModelProviderServiceSpec) ModelProviderService {
	return &modelProviderService{
		providers:      spec.ModelProviderStore,
		secrets:        spec.SecretService,
		atomicExecutor: spec.AtomicExecutor,
	}
}

func (s *modelProviderService) CreateForOrganisation(ctx context.Context, orgID string, params CreateModelProviderParams) (*models.ModelProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Organisation ID is required.",
		}
	}
	return s.create(ctx, &orgID, params)
}

func (s *modelProviderService) CreateForPlatform(ctx context.Context, params CreateModelProviderParams) (*models.ModelProvider, error) {
	return s.create(ctx, nil, params)
}

func (s *modelProviderService) create(ctx context.Context, orgID *string, params CreateModelProviderParams) (*models.ModelProvider, error) {
	if err := validateModelProvider(params); err != nil {
		return nil, err
	}

	provider := &models.ModelProvider{
		OrgID:     orgID,
		Name:      params.Name,
		APIFormat: params.APIFormat,
		BaseURL:   params.BaseURL,
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		secret, err := s.secrets.CreateInternal(txCtx, orgID, params.Name, params.Credentials)
		if err != nil {
			return err
		}

		provider.CredentialSecretID = secret.ID
		return s.providers.Create(txCtx, provider)
	})
	if err != nil {
		return nil, err
	}
	return provider, nil
}

func validateModelProvider(params CreateModelProviderParams) error {
	if strings.TrimSpace(params.Name) == "" {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Model provider name is required.",
		}
	}

	switch params.APIFormat {
	case models.ModelAPIFormatOpenAIChatCompletions,
		models.ModelAPIFormatAnthropicMessages:
	default:
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Model provider API format is unsupported.",
		}
	}

	baseURL, err := url.Parse(params.BaseURL)
	if err != nil || baseURL.Hostname() == "" ||
		(baseURL.Scheme != "http" && baseURL.Scheme != "https") {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Model provider base URL must be an absolute HTTP or HTTPS URL.",
		}
	}

	if len(params.Credentials) == 0 {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Model provider credentials are required.",
		}
	}
	return nil
}
