package services

import (
	"context"
	"net/url"
	"strings"
	"time"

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
	RenameForOrganisation(ctx context.Context, orgID, providerID, name string) (*models.ModelProvider, error)
	RetireForOrganisation(ctx context.Context, orgID, providerID string) error
	InternalCompleteRetirement(ctx context.Context, providerID string) error
	InternalRequestGatewaySynchronization(ctx context.Context, providerID string) error
}

type ModelProviderServiceSpec struct {
	GatewayEnabled     bool
	PermissionService  auth.PermissionService
	ModelProviderStore stores.ModelProviderStore
	SecretService      SecretService
	AtomicExecutor     stores.AtomicExecutor
	Enqueuer           ModelProviderEnqueuer
	RunStore           stores.RunStore
}

type modelProviderService struct {
	gatewayEnabled bool
	permissions    auth.PermissionService
	providers      stores.ModelProviderStore
	secrets        SecretService
	atomicExecutor stores.AtomicExecutor
	enqueuer       ModelProviderEnqueuer
	runs           stores.RunStore
}

func NewModelProviderService(spec ModelProviderServiceSpec) ModelProviderService {
	return &modelProviderService{
		gatewayEnabled: spec.GatewayEnabled,
		permissions:    spec.PermissionService,
		providers:      spec.ModelProviderStore,
		secrets:        spec.SecretService,
		atomicExecutor: spec.AtomicExecutor,
		enqueuer:       spec.Enqueuer,
		runs:           spec.RunStore,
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
		"",
		auth.ModelProviderCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, &orgID, params)
}

func (s *modelProviderService) CreateForPlatform(
	ctx context.Context,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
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
	if s.gatewayEnabled {
		markModelProviderSyncPending(provider)
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		secret, err := s.secrets.CreateInternal(txCtx, orgID, params.Name, params.Credentials)
		if err != nil {
			return err
		}

		provider.CredentialSecretID = &secret.ID
		err = s.providers.Create(txCtx, provider)
		if apperrors.IsCode(err, apperrors.CodeAlreadyExists) {
			return apperrors.AlreadyExists("Model provider", params.Name)
		}
		if err != nil {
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

	provider, err := s.providers.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOrganisationCanReadProvider(provider, orgID); err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		provider.ID,
		auth.ModelProviderRead,
	); err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *modelProviderService) GetForPlatform(ctx context.Context, id string) (*models.ModelProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	provider, err := s.providers.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkPlatformCanManageProvider(provider); err != nil {
		return nil, err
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
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}
	return s.providers.List(ctx, nil, auth.ResourceAccess{All: true}, params)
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
		providerID,
		auth.ModelProviderWrite,
	); err != nil {
		return nil, err
	}

	return s.rotateCredentials(ctx, providerID, credentials, func(provider *models.ModelProvider) error {
		return checkOrganisationCanWriteProvider(provider, orgID)
	})
}

func (s *modelProviderService) RotateCredentialsForPlatform(
	ctx context.Context,
	providerID string,
	credentials models.SecretData,
) (*models.ModelProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	return s.rotateCredentials(ctx, providerID, credentials, checkPlatformCanManageProvider)
}

func (s *modelProviderService) rotateCredentials(
	ctx context.Context,
	providerID string,
	credentials models.SecretData,
	checkAccess func(*models.ModelProvider) error,
) (*models.ModelProvider, error) {
	var provider *models.ModelProvider

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.providers.GetForUpdate(txCtx, providerID)
		if err != nil {
			return err
		}

		if err := checkAccess(locked); err != nil {
			return err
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

func (s *modelProviderService) updateProviderCredentials(
	ctx context.Context,
	provider *models.ModelProvider,
	credentials models.SecretData,
) error {
	if err := s.secrets.UpdateInternal(
		ctx,
		provider.OrgID,
		*provider.CredentialSecretID,
		credentials,
	); err != nil {
		return err
	}

	return s.requestGatewaySynchronization(ctx, provider)
}

func (s *modelProviderService) InternalRequestGatewaySynchronization(ctx context.Context, providerID string) error {
	provider, err := s.providers.GetForUpdate(ctx, providerID)
	if err != nil {
		return err
	}
	return s.requestGatewaySynchronization(ctx, provider)
}

func (s *modelProviderService) requestGatewaySynchronization(
	ctx context.Context,
	provider *models.ModelProvider,
) error {
	provider.Generation++
	if s.gatewayEnabled {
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

func (s *modelProviderService) RenameForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
	name string,
) (*models.ModelProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}
	if err := validateModelProviderName(name); err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		providerID,
		auth.ModelProviderWrite,
	); err != nil {
		return nil, err
	}

	var provider *models.ModelProvider
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.providers.GetForUpdate(txCtx, providerID)
		if err != nil {
			return err
		}
		if err := checkOrganisationCanWriteProvider(locked, orgID); err != nil {
			return err
		}

		err = s.providers.UpdateName(txCtx, locked.ID, name)
		if apperrors.IsCode(err, apperrors.CodeAlreadyExists) {
			return apperrors.AlreadyExists("Model provider", name)
		}
		if err != nil {
			return err
		}

		provider, err = s.providers.Get(txCtx, locked.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *modelProviderService) RetireForOrganisation(ctx context.Context, orgID, providerID string) error {
	if strings.TrimSpace(orgID) == "" {
		return apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		providerID,
		auth.ModelProviderDelete,
	); err != nil {
		return err
	}

	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.providers.GetForUpdate(txCtx, providerID)
		if err != nil {
			return err
		}
		alreadyRetired := locked.IsOwnedByOrganisation(orgID) && locked.IsRetired()
		if alreadyRetired {
			return nil
		}
		if err := checkOrganisationCanWriteProvider(locked, orgID); err != nil {
			return err
		}

		inUse, err := s.runs.HasUnfinishedRunUsingModelProvider(txCtx, locked.ID)
		if err != nil {
			return err
		}
		if inUse {
			return apperrors.ModelProviderInUse(locked.ID)
		}

		if err := s.providers.UpdateDeletionTimestamp(txCtx, locked.ID, time.Now().UTC()); err != nil {
			return err
		}
		return s.enqueuer.EnqueueAfterCommit(txCtx, modelprovider.ModelProviderOperand{ID: locked.ID})
	})
}

func (s *modelProviderService) InternalCompleteRetirement(ctx context.Context, providerID string) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.providers.GetForUpdate(txCtx, providerID)
		if err != nil {
			return err
		}
		if !locked.IsRetired() || locked.DeletedAt != nil {
			return nil
		}

		return s.deleteCredentialAndSoftDelete(txCtx, locked)
	})
}

func (s *modelProviderService) deleteCredentialAndSoftDelete(ctx context.Context, provider *models.ModelProvider) error {
	if provider.CredentialSecretID != nil {
		if err := s.providers.ClearCredentialSecret(ctx, provider.ID); err != nil {
			return err
		}
		if err := s.secrets.DeleteInternal(ctx, provider.OrgID, *provider.CredentialSecretID); err != nil {
			return err
		}
	}

	return s.providers.SoftDelete(ctx, provider.ID, time.Now().UTC())
}

func (s *modelProviderService) UpsertForPlatform(
	ctx context.Context,
	params CreateModelProviderParams,
) (*models.ModelProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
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
		*provider.CredentialSecretID,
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

func checkOrganisationCanReadProvider(provider *models.ModelProvider, orgID string) error {
	if provider.IsRetired() || !provider.IsVisibleToOrganisation(orgID) {
		return apperrors.NotFound("Model provider not found.")
	}
	return nil
}

func checkOrganisationCanWriteProvider(provider *models.ModelProvider, orgID string) error {
	switch {
	case provider.IsRetired():
		return apperrors.NotFound("Model provider not found.")
	case provider.IsOwnedByOrganisation(orgID):
		return nil
	case provider.IsPlatformManaged():
		return apperrors.Forbidden("Platform model providers are managed by the operator.")
	default:
		return apperrors.NotFound("Model provider not found.")
	}
}

func checkPlatformCanManageProvider(provider *models.ModelProvider) error {
	if !provider.IsPlatformManaged() || provider.IsRetired() {
		return apperrors.NotFound("Model provider not found.")
	}
	return nil
}

func (s *modelProviderService) enqueueSynchronization(
	ctx context.Context,
	providerID string,
) error {
	if s.gatewayEnabled {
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
	if err := validateModelProviderName(params.Name); err != nil {
		return err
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

func validateModelProviderName(name string) error {
	if strings.TrimSpace(name) == "" {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "Model provider name is required.",
		}
	}
	return nil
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
