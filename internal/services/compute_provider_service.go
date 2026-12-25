package services

import (
	"context"
	"errors"
	"strings"

	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator/computeprovider"
	"github.com/axernel-labs/axernel/pkg/compute"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
)

type CreateComputeProviderInput struct {
	MaxLifetimeMinutes *int32
	IdleTimeoutMinutes *int32
	PreloadImages      bool
	Name               string
	Type               models.ComputeProviderType
	Configuration      models.ComputeProviderConfiguration
	Credentials        models.SecretData
}

type ComputeProviderService interface {
	CreateForOrganisation(
		ctx context.Context,
		orgID string,
		input CreateComputeProviderInput,
	) (*models.ComputeProvider, error)
	CreateForPlatform(ctx context.Context, input CreateComputeProviderInput) (*models.ComputeProvider, error)
	UpsertForPlatform(ctx context.Context, input CreateComputeProviderInput) (*models.ComputeProvider, error)
	GetForOrganisation(ctx context.Context, orgID string, providerID string) (*models.ComputeProvider, error)
	ListForOrganisation(
		ctx context.Context,
		orgID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.ComputeProvider], error)
	RenameForOrganisation(ctx context.Context, orgID, providerID, name string) (*models.ComputeProvider, error)
	RotateCredentialsForOrganisation(
		ctx context.Context,
		orgID string,
		providerID string,
		credentials models.SecretData,
	) (*models.ComputeProvider, error)
	GetForPlatform(ctx context.Context, providerID string) (*models.ComputeProvider, error)
	SetDefaultForOrganisation(ctx context.Context, orgID string, providerID string) error
	SetDefaultForPlatform(ctx context.Context, providerID string) error
	ResolveForOrganisation(ctx context.Context, orgID string, providerID *string) (*models.ComputeProvider, error)
}

type ComputeProviderServiceSpec struct {
	PermissionService    auth.PermissionService
	ComputeProviderStore stores.ComputeProviderStore
	ComputeInstanceStore stores.ComputeInstanceStore
	SecretService        SecretService
	AtomicExecutor       stores.AtomicExecutor
	CredentialVerifier   ComputeProviderCredentialVerifier
}

type computeProviderService struct {
	permissions        auth.PermissionService
	providersStore     stores.ComputeProviderStore
	instancesStore     stores.ComputeInstanceStore
	secrets            SecretService
	atomicExecutor     stores.AtomicExecutor
	credentialVerifier ComputeProviderCredentialVerifier
}

func NewComputeProviderService(spec ComputeProviderServiceSpec) ComputeProviderService {
	return &computeProviderService{
		permissions:        spec.PermissionService,
		providersStore:     spec.ComputeProviderStore,
		instancesStore:     spec.ComputeInstanceStore,
		secrets:            spec.SecretService,
		atomicExecutor:     spec.AtomicExecutor,
		credentialVerifier: spec.CredentialVerifier,
	}
}

func (s *computeProviderService) CreateForOrganisation(
	ctx context.Context,
	orgID string,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		"",
		auth.ComputeProviderCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, &orgID, input)
}

func (s *computeProviderService) CreateForPlatform(
	ctx context.Context,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	return s.create(ctx, nil, input)
}

func (s *computeProviderService) create(
	ctx context.Context,
	orgID *string,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	input = withDefaultIdleTimeout(input)
	if err := validateComputeProviderInput(input); err != nil {
		return nil, err
	}

	provider, err := s.newProvider(ctx, orgID, input)
	if err != nil {
		return nil, err
	}

	var created *models.ComputeProvider
	err = s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.saveNewProvider(txCtx, provider, input.Credentials)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *computeProviderService) newProvider(
	ctx context.Context,
	orgID *string,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	provider := &models.ComputeProvider{
		OrgID:              orgID,
		Name:               input.Name,
		Type:               input.Type,
		Configuration:      input.Configuration,
		PreloadImages:      input.PreloadImages,
		MaxLifetimeMinutes: input.MaxLifetimeMinutes,
		IdleTimeoutMinutes: input.IdleTimeoutMinutes,
	}

	identity, err := s.resolveIdentity(ctx, provider, input.Credentials)
	if err != nil {
		return nil, err
	}
	provider.ProviderIdentity = identity
	return provider, nil
}

func (s *computeProviderService) saveNewProvider(
	ctx context.Context,
	provider *models.ComputeProvider,
	credentials models.SecretData,
) (*models.ComputeProvider, error) {
	if len(credentials) > 0 {
		secret, err := s.secrets.CreateInternal(ctx, provider.OrgID, provider.Name, credentials)
		if err != nil {
			return nil, err
		}

		provider.CredentialSecretID = &secret.ID
	}

	return s.providersStore.Create(ctx, provider)
}

func withDefaultIdleTimeout(input CreateComputeProviderInput) CreateComputeProviderInput {
	if input.Type != models.ComputeProviderModal || input.IdleTimeoutMinutes != nil {
		return input
	}
	if input.MaxLifetimeMinutes != nil && *input.MaxLifetimeMinutes <= models.ModalDefaultIdleTimeoutMinutes {
		return input
	}
	idleTimeout := int32(models.ModalDefaultIdleTimeoutMinutes)
	input.IdleTimeoutMinutes = &idleTimeout
	return input
}

func validateComputeProviderName(name string) error {
	if strings.TrimSpace(name) == "" {
		return apperrors.InvalidRequest("Compute provider name is required.")
	}
	return nil
}

func validateComputeProviderInput(input CreateComputeProviderInput) error {
	switch {
	case input.MaxLifetimeMinutes != nil && *input.MaxLifetimeMinutes <= 0:
		return apperrors.InvalidRequest("Compute provider maximum lifetime must be positive.")
	case input.IdleTimeoutMinutes != nil && *input.IdleTimeoutMinutes < 0:
		return apperrors.InvalidRequest("Compute provider idle timeout must be nonnegative.")
	case input.MaxLifetimeMinutes != nil && input.IdleTimeoutMinutes != nil &&
		*input.IdleTimeoutMinutes >= *input.MaxLifetimeMinutes:
		return apperrors.InvalidRequest("Compute provider idle timeout must be less than its maximum lifetime.")
	}

	if err := validateComputeProviderName(input.Name); err != nil {
		return err
	}
	if err := computeprovider.ValidateConfiguration(input.Type, input.Configuration); err != nil {
		return err
	}
	if err := computeprovider.ValidateLifetime(input.Type, input.MaxLifetimeMinutes); err != nil {
		return err
	}
	if input.PreloadImages && input.Type != models.ComputeProviderDocker && input.Type != models.ComputeProviderModal {
		return apperrors.InvalidRequest("Image preloading is supported only for Docker and Modal providers.")
	}
	return computeprovider.ValidateCredentials(input.Type, input.Credentials)
}

func (s *computeProviderService) GetForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
) (*models.ComputeProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, err
	}

	if !provider.IsVisibleToOrganisation(orgID) {
		return nil, apperrors.NotFound("Compute provider not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		provider.ID,
		auth.ComputeProviderRead,
	); err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *computeProviderService) ListForOrganisation(
	ctx context.Context,
	orgID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ComputeProvider], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.OrganisationScope(orgID), auth.ResourceComputeProviders)
	if err != nil {
		return nil, err
	}

	return s.providersStore.List(ctx, orgID, access, params)
}

func (s *computeProviderService) RenameForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
	name string,
) (*models.ComputeProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}
	if err := validateComputeProviderName(name); err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		providerID,
		auth.ComputeProviderWrite,
	); err != nil {
		return nil, err
	}

	provider, err := s.providersStore.UpdateName(ctx, orgID, providerID, name)
	switch {
	case apperrors.IsNotFound(err):
		return nil, apperrors.NotFound("Compute provider not found.")
	case apperrors.IsCode(err, apperrors.CodeAlreadyExists):
		return nil, apperrors.AlreadyExists("Compute provider", name)
	}
	return provider, err
}

func (s *computeProviderService) RotateCredentialsForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
	credentials models.SecretData,
) (*models.ComputeProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}
	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		providerID,
		auth.ComputeProviderWrite,
	); err != nil {
		return nil, err
	}

	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, apperrors.WithNotFoundMessage(err, "Compute provider not found.")
	}
	if !provider.IsOwnedByOrganisation(orgID) || provider.DeletionTimestamp != nil {
		return nil, apperrors.NotFound("Compute provider not found.")
	}
	if provider.CredentialSecretID == nil {
		return nil, apperrors.InvalidRequest("This compute provider does not use credentials.")
	}
	if err := computeprovider.ValidateCredentials(provider.Type, credentials); err != nil {
		return nil, err
	}
	if err := s.verifyCredentials(ctx, provider, credentials); err != nil {
		return nil, err
	}
	if err := s.secrets.UpdateInternal(ctx, provider.OrgID, *provider.CredentialSecretID, credentials); err != nil {
		return nil, err
	}
	return provider, nil
}

func (s *computeProviderService) resolveIdentity(
	ctx context.Context,
	provider *models.ComputeProvider,
	credentials models.SecretData,
) (*string, error) {
	identity, err := s.credentialVerifier.ResolveIdentity(ctx, *provider, credentials)
	switch {
	case err == nil:
		return identity, nil
	case errors.Is(err, compute.ErrCredentialsRefused):
		return nil, apperrors.ComputeProviderCredentialsRefused(err)
	case errors.Is(err, compute.ErrIdentityNotFound):
		return nil, apperrors.ComputeProviderIdentityNotFound(err)
	default:
		return nil, apperrors.ComputeProviderUnavailable(err)
	}
}

func (s *computeProviderService) verifyCredentials(
	ctx context.Context,
	provider *models.ComputeProvider,
	credentials models.SecretData,
) error {
	identity, err := s.resolveIdentity(ctx, provider, credentials)
	if err != nil {
		return err
	}
	if !apiequality.Semantic.DeepEqual(provider.ProviderIdentity, identity) {
		return apperrors.ComputeProviderIdentityMismatch()
	}

	verificationErr := s.credentialVerifier.Verify(ctx, *provider, credentials)
	switch {
	case verificationErr == nil:
		return nil
	case errors.Is(verificationErr, compute.ErrCredentialsRefused):
		return apperrors.ComputeProviderCredentialsRefused(verificationErr)
	case !errors.Is(verificationErr, compute.ErrAppNotFound):
		return apperrors.ComputeProviderUnavailable(verificationErr)
	}

	// The app is created on first use, so a missing one is wrong only if sandboxes are already running in it.
	inUse, err := s.instancesStore.HasLiveForProvider(ctx, provider.ID)
	if err != nil {
		return err
	}
	if inUse {
		return apperrors.ComputeProviderInUse(verificationErr)
	}
	return nil
}

func (s *computeProviderService) GetForPlatform(
	ctx context.Context,
	providerID string,
) (*models.ComputeProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}

	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, err
	}

	if !provider.IsPlatformManaged() {
		return nil, apperrors.NotFound("Compute provider not found.")
	}

	return provider, nil
}

func (s *computeProviderService) UpsertForPlatform(
	ctx context.Context,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return nil, err
	}
	input = withDefaultIdleTimeout(input)
	if err := validateComputeProviderInput(input); err != nil {
		return nil, err
	}

	var provider *models.ComputeProvider
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := s.providersStore.GetPlatformProviderByName(txCtx, input.Name)
		switch {
		case apperrors.IsNotFound(err):
			provider, err = s.newProvider(txCtx, nil, input)
			if err != nil {
				return err
			}
			provider, err = s.saveNewProvider(txCtx, provider, input.Credentials)
		case err != nil:
			return err
		default:
			provider, err = s.updatePlatformProvider(txCtx, existing, input)
		}
		return err
	})
	if err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *computeProviderService) updatePlatformProvider(
	ctx context.Context,
	provider *models.ComputeProvider,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	switch {
	case provider.DeletionTimestamp != nil:
		return nil, apperrors.InvalidRequest("Seeded compute provider is pending deletion.")
	case provider.Type != input.Type:
		return nil, apperrors.InvalidRequest("Seeded compute provider type differs. Use a new provider name.")
	case !apiequality.Semantic.DeepEqual(provider.Configuration, input.Configuration):
		return nil, apperrors.InvalidRequest(
			"Seeded compute provider configuration differs. Update the provider explicitly.",
		)
	}

	changed, err := s.providerCredentialsChanged(ctx, provider, input.Credentials)
	if err != nil {
		return nil, err
	}
	if !changed && provider.PreloadImages == input.PreloadImages &&
		apiequality.Semantic.DeepEqual(provider.MaxLifetimeMinutes, input.MaxLifetimeMinutes) &&
		apiequality.Semantic.DeepEqual(provider.IdleTimeoutMinutes, input.IdleTimeoutMinutes) {
		return provider, nil
	}

	if changed {
		if err := s.verifyCredentials(ctx, provider, input.Credentials); err != nil {
			return nil, err
		}
		if err := s.secrets.UpdateInternal(ctx, provider.OrgID, *provider.CredentialSecretID, input.Credentials); err != nil {
			return nil, err
		}
	}
	provider.PreloadImages = input.PreloadImages
	provider.MaxLifetimeMinutes = input.MaxLifetimeMinutes
	provider.IdleTimeoutMinutes = input.IdleTimeoutMinutes

	return s.providersStore.UpdatePlatform(ctx, provider)
}

func (s *computeProviderService) providerCredentialsChanged(
	ctx context.Context,
	provider *models.ComputeProvider,
	credentials models.SecretData,
) (bool, error) {
	if len(credentials) == 0 {
		return false, nil
	}
	if provider.CredentialSecretID == nil {
		return false, apperrors.Internal("Compute provider credentials are missing.", nil)
	}

	for key, expected := range credentials {
		current, err := s.secrets.ResolveInternal(ctx, provider.OrgID, *provider.CredentialSecretID, key)
		if err != nil {
			return false, err
		}
		if current != expected {
			return true, nil
		}
	}
	return false, nil
}

func (s *computeProviderService) SetDefaultForOrganisation(
	ctx context.Context,
	orgID string,
	providerID string,
) error {
	if strings.TrimSpace(orgID) == "" {
		return apperrors.InvalidRequest("Organisation ID is required.")
	}

	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return err
	}

	if !provider.IsOwnedByOrganisation(orgID) {
		return apperrors.NotFound("Compute provider not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		provider.ID,
		auth.ComputeProviderWrite,
	); err != nil {
		return err
	}

	return s.setDefault(ctx, provider)
}

func (s *computeProviderService) SetDefaultForPlatform(
	ctx context.Context,
	providerID string,
) error {
	if err := s.permissions.RequireSystemAccess(ctx); err != nil {
		return err
	}

	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return err
	}

	if !provider.IsPlatformManaged() {
		return apperrors.NotFound("Compute provider not found.")
	}

	return s.setDefault(ctx, provider)
}

func (s *computeProviderService) setDefault(
	ctx context.Context,
	provider *models.ComputeProvider,
) error {
	if provider.DeletionTimestamp != nil {
		return apperrors.InvalidRequest(
			"A compute provider pending deletion cannot be the default.",
		)
	}

	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.providersStore.ClearDefault(txCtx, provider.OrgID); err != nil {
			return err
		}

		return s.providersStore.SetDefault(txCtx, provider.ID)
	})
}

func (s *computeProviderService) ResolveForOrganisation(
	ctx context.Context,
	orgID string,
	providerID *string,
) (*models.ComputeProvider, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if providerID != nil {
		if strings.TrimSpace(*providerID) == "" {
			return nil, apperrors.InvalidRequest("Compute provider ID must not be blank.")
		}

		return s.providersStore.GetAvailableForOrganisation(ctx, orgID, *providerID)
	}

	return s.resolveDefault(ctx, orgID)
}

func (s *computeProviderService) resolveDefault(
	ctx context.Context,
	orgID string,
) (*models.ComputeProvider, error) {
	provider, err := s.providersStore.GetDefault(ctx, &orgID)
	switch {
	case err == nil:
		return provider, nil
	case !apperrors.IsNotFound(err):
		return nil, err
	}

	provider, err = s.providersStore.GetDefault(ctx, nil)
	if apperrors.IsNotFound(err) {
		return nil, &apperrors.Error{
			Code:    apperrors.CodeInvalidConfiguration,
			Message: "No default compute provider is configured for this organisation or the platform.",
		}
	}

	return provider, err
}
