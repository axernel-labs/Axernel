package services

import (
	"context"
	"net/url"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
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
	ListForOrganisation(
		ctx context.Context,
		orgID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.ModelProvider], error)
	ListForPlatform(ctx context.Context, params stores.ListParams) (*stores.PaginatedResult[models.ModelProvider], error)
	CreateForOrganisation(ctx context.Context, orgID string, params CreateModelProviderParams) (*models.ModelProvider, error)
	CreateForPlatform(ctx context.Context, params CreateModelProviderParams) (*models.ModelProvider, error)
	GetForOrganisation(ctx context.Context, orgID, id string) (*models.ModelProvider, error)
	GetForPlatform(ctx context.Context, id string) (*models.ModelProvider, error)
}

type ModelProviderServiceSpec struct {
	PermissionService  auth.PermissionService
	ModelProviderStore stores.ModelProviderStore
	SecretService      SecretService
	AtomicExecutor     stores.AtomicExecutor
}

type modelProviderService struct {
	permissions    auth.PermissionService
	providers      stores.ModelProviderStore
	secrets        SecretService
	atomicExecutor stores.AtomicExecutor
}

func NewModelProviderService(spec ModelProviderServiceSpec) ModelProviderService {
	return &modelProviderService{
		permissions:    spec.PermissionService,
		providers:      spec.ModelProviderStore,
		secrets:        spec.SecretService,
		atomicExecutor: spec.AtomicExecutor,
	}
}

func (s *modelProviderService) CreateForOrganisation(
	ctx context.Context,
	orgID string,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceModelProviders,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, &orgID, params)
}

func (s *modelProviderService) CreateForPlatform(
	ctx context.Context,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceModelProviders,
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, nil, params)
}

func (s *modelProviderService) create(
	ctx context.Context,
	orgID *string,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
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

func (s *modelProviderService) GetForOrganisation(
	ctx context.Context,
	orgID, id string,
) (*models.ModelProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	provider, err := s.get(ctx, &orgID, id)
	if err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceModelProviders,
		provider.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *modelProviderService) GetForPlatform(ctx context.Context, id string) (*models.ModelProvider, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceModelProviders,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return s.get(ctx, nil, id)
}

func (s *modelProviderService) get(ctx context.Context, orgID *string, id string) (*models.ModelProvider, error) {
	provider, err := s.providers.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !providerBelongsToOwner(provider, orgID) {
		return nil, apperrors.NotFound("Model provider not found.")
	}
	return provider, nil
}

func (s *modelProviderService) ListForOrganisation(
	ctx context.Context, orgID string, params stores.ListParams) (*stores.PaginatedResult[models.ModelProvider], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.OrganisationScope(orgID), auth.ResourceModelProviders)
	if err != nil {
		return nil, err
	}
	return s.providers.List(ctx, &orgID, access, params)
}

func (s *modelProviderService) ListForPlatform(
	ctx context.Context,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ModelProvider], error) {
	if err := s.permissions.CheckPlatformResourceAccess(ctx, auth.ResourceModelProviders, auth.ActionList); err != nil {
		return nil, err
	}
	return s.providers.List(ctx, nil, auth.ResourceAccess{All: true}, params)
}

func providerBelongsToOwner(provider *models.ModelProvider, orgID *string) bool {
	if orgID == nil {
		return provider.IsPlatformManaged()
	}
	return provider.OrgID != nil && *provider.OrgID == *orgID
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
