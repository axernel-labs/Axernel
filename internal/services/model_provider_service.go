package services

import (
	"context"
	"net/url"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/worker/modelprovider"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const modelProviderAPIKey = "apiKey"

type ModelProviderEnqueuer interface {
	EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error
}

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
	UpsertForPlatform(ctx context.Context, params CreateModelProviderParams) (*models.ModelProvider, error)
	GetForOrganisation(ctx context.Context, orgID, id string) (*models.ModelProvider, error)
	GetForPlatform(ctx context.Context, id string) (*models.ModelProvider, error)
	RotateCredentialsForOrganisation(
		ctx context.Context,
		orgID string,
		providerID string,
		credentials models.SecretData,
	) (*models.ModelProvider, error)
	RotateCredentialsForPlatform(
		ctx context.Context,
		providerID string,
		credentials models.SecretData,
	) (*models.ModelProvider, error)
}

type ModelProviderServiceSpec struct {
	AIGatewayEnabled   bool
	PermissionService  auth.PermissionService
	ModelProviderStore stores.ModelProviderStore
	SecretService      SecretService
	AtomicExecutor     stores.AtomicExecutor
	Enqueuer           ModelProviderEnqueuer
}

type modelProviderService struct {
	aiGatewayEnabled bool
	permissions      auth.PermissionService
	providers        stores.ModelProviderStore
	secrets          SecretService
	atomicExecutor   stores.AtomicExecutor
	enqueuer         ModelProviderEnqueuer
}

func NewModelProviderService(spec ModelProviderServiceSpec) ModelProviderService {
	return &modelProviderService{
		aiGatewayEnabled: spec.AIGatewayEnabled,
		permissions:      spec.PermissionService,
		providers:        spec.ModelProviderStore,
		secrets:          spec.SecretService,
		atomicExecutor:   spec.AtomicExecutor,
		enqueuer:         spec.Enqueuer,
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
		OrgID:      orgID,
		Name:       params.Name,
		APIFormat:  params.APIFormat,
		BaseURL:    params.BaseURL,
		Generation: 1,
	}
	if s.aiGatewayEnabled {
		markModelProviderSyncPending(provider)
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		secret, err := s.secrets.CreateInternal(txCtx, orgID, params.Name, params.Credentials)
		if err != nil {
			return err
		}

		provider.CredentialSecretID = secret.ID
		if err := s.providers.Create(txCtx, provider); err != nil {
			return err
		}

		return s.enqueueSynchronization(txCtx, provider.ID)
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

func (s *modelProviderService) RotateCredentialsForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
	credentials models.SecretData,
) (*models.ModelProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceModelProviders,
		providerID,
		auth.ActionWrite,
	); err != nil {
		return nil, err
	}

	return s.rotateCredentials(ctx, &orgID, providerID, credentials)
}

func (s *modelProviderService) RotateCredentialsForPlatform(
	ctx context.Context,
	providerID string,
	credentials models.SecretData,
) (*models.ModelProvider, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceModelProviders,
		auth.ActionWrite,
	); err != nil {
		return nil, err
	}

	return s.rotateCredentials(ctx, nil, providerID, credentials)
}

func (s *modelProviderService) rotateCredentials(
	ctx context.Context,
	orgID *string,
	providerID string,
	credentials models.SecretData,
) (*models.ModelProvider, error) {
	var provider *models.ModelProvider

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.providers.GetForUpdate(txCtx, providerID)
		if err != nil {
			return err
		}

		if !providerBelongsToOwner(locked, orgID) {
			return apperrors.NotFound("Model provider not found.")
		}

		if err := validateModelProviderCredentials(locked.APIFormat, credentials); err != nil {
			return err
		}

		if err := s.updateProviderCredentials(txCtx, locked, credentials); err != nil {
			return err
		}

		provider = locked
		return nil
	})
	if err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *modelProviderService) enqueueSynchronization(
	ctx context.Context,
	providerID string,
) error {
	if s.aiGatewayEnabled {
		return s.enqueuer.EnqueueAfterCommit(ctx, modelprovider.ModelProviderOperand{ID: providerID})
	}
	return nil
}

func markModelProviderSyncPending(provider *models.ModelProvider) {
	meta.SetStatusCondition(
		&provider.Status.Conditions,
		metav1.Condition{
			Type:               models.ModelProviderGatewaySyncedCondition,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: provider.Generation,
			Reason:             models.ModelProviderReasonSyncPending,
			Message:            "Provider configuration requires gateway synchronization.",
		},
	)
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

	return validateModelProviderCredentials(params.APIFormat, params.Credentials)
}

func validateModelProviderCredentials(format models.ModelAPIFormat, credentials models.SecretData) error {
	switch format {
	case models.ModelAPIFormatOpenAIChatCompletions,
		models.ModelAPIFormatAnthropicMessages:
		if strings.TrimSpace(credentials[modelProviderAPIKey]) == "" {
			return apperrors.InvalidRequest("Model provider credentials must contain a nonempty apiKey.")
		}
		return nil
	default:
		return apperrors.InvalidRequest("Model provider API format is unsupported.")
	}
}

func (s *modelProviderService) UpsertForPlatform(
	ctx context.Context,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceModelProviders,
		auth.ActionWrite,
	); err != nil {
		return nil, err
	}
	if err := validateModelProvider(params); err != nil {
		return nil, err
	}

	var provider *models.ModelProvider
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := s.providers.GetPlatformProviderByName(txCtx, params.Name)
		switch {
		case apperrors.IsNotFound(err):
			provider, err = s.create(txCtx, nil, params)
		case err != nil:
			return err
		default:
			provider, err = s.updateSeededProvider(txCtx, existing.ID, params)
		}

		return err
	})
	if err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *modelProviderService) updateSeededProvider(
	ctx context.Context,
	providerID string,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
	provider, err := s.providers.GetForUpdate(ctx, providerID)
	if err != nil {
		return nil, err
	}

	if err := validateSeededProviderConfiguration(provider, params); err != nil {
		return nil, err
	}

	currentAPIKey, err := s.secrets.ResolveInternal(
		ctx,
		provider.OrgID,
		provider.CredentialSecretID,
		modelProviderAPIKey,
	)
	if err != nil {
		return nil, err
	}
	if currentAPIKey == params.Credentials[modelProviderAPIKey] {
		return provider, nil
	}

	if err := s.updateProviderCredentials(ctx, provider, params.Credentials); err != nil {
		return nil, err
	}

	return provider, nil
}

func validateSeededProviderConfiguration(
	provider *models.ModelProvider,
	params CreateModelProviderParams,
) error {
	switch {
	case provider.APIFormat != params.APIFormat:
		return apperrors.InvalidRequest(
			"Seeded model provider API format differs. Use a new provider name.",
		)
	case provider.BaseURL != params.BaseURL:
		return apperrors.InvalidRequest(
			"Seeded model provider base URL differs. Use a new provider name.",
		)
	default:
		return nil
	}
}

func (s *modelProviderService) updateProviderCredentials(
	ctx context.Context,
	provider *models.ModelProvider,
	credentials models.SecretData,
) error {
	if err := s.secrets.UpdateInternal(
		ctx,
		provider.OrgID,
		provider.CredentialSecretID,
		credentials,
	); err != nil {
		return err
	}

	provider.Generation++
	if s.aiGatewayEnabled {
		markModelProviderSyncPending(provider)
	} else {
		meta.RemoveStatusCondition(
			&provider.Status.Conditions,
			models.ModelProviderGatewaySyncedCondition,
		)
	}

	if err := s.providers.UpdateGenerationAndStatus(ctx, provider); err != nil {
		return err
	}

	return s.enqueueSynchronization(ctx, provider.ID)
}
