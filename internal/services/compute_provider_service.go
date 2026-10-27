package services

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator/computeprovider"
)

type CreateComputeProviderInput struct {
	Name          string
	Type          models.ComputeProviderType
	Configuration models.ComputeProviderConfiguration
	Credentials   models.SecretData
}

type ComputeProviderService interface {
	CreateForOrganisation(
		ctx context.Context,
		orgID string,
		input CreateComputeProviderInput,
	) (*models.ComputeProvider, error)
	CreateForPlatform(ctx context.Context, input CreateComputeProviderInput) (*models.ComputeProvider, error)
	GetForOrganisation(ctx context.Context, orgID string, providerID string) (*models.ComputeProvider, error)
	GetForPlatform(ctx context.Context, providerID string) (*models.ComputeProvider, error)
}

type ComputeProviderServiceSpec struct {
	PermissionService    auth.PermissionService
	ComputeProviderStore stores.ComputeProviderStore
	SecretService        SecretService
	AtomicExecutor       stores.AtomicExecutor
}

type computeProviderService struct {
	permissions    auth.PermissionService
	providersStore stores.ComputeProviderStore
	secrets        SecretService
	atomicExecutor stores.AtomicExecutor
}

func NewComputeProviderService(spec ComputeProviderServiceSpec) ComputeProviderService {
	return &computeProviderService{
		permissions:    spec.PermissionService,
		providersStore: spec.ComputeProviderStore,
		secrets:        spec.SecretService,
		atomicExecutor: spec.AtomicExecutor,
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
		auth.ResourceComputeProviders,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, &orgID, input)
}

func (s *computeProviderService) CreateForPlatform(
	ctx context.Context,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceComputeProviders,
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.create(ctx, nil, input)
}

func (s *computeProviderService) create(
	ctx context.Context,
	orgID *string,
	input CreateComputeProviderInput,
) (*models.ComputeProvider, error) {
	if strings.TrimSpace(input.Name) == "" {
		return nil, apperrors.InvalidRequest("Compute provider name is required.")
	}

	if err := computeprovider.ValidateConfiguration(input.Type, input.Configuration); err != nil {
		return nil, err
	}

	if err := computeprovider.ValidateCredentials(input.Type, input.Credentials); err != nil {
		return nil, err
	}

	provider := &models.ComputeProvider{
		OrgID:         orgID,
		Name:          input.Name,
		Type:          input.Type,
		Configuration: input.Configuration,
	}

	var created *models.ComputeProvider

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if len(input.Credentials) > 0 {
			secret, err := s.secrets.CreateInternal(txCtx, orgID, input.Name, input.Credentials)
			if err != nil {
				return err
			}

			provider.CredentialSecretID = &secret.ID
		}

		var err error
		created, err = s.providersStore.Create(txCtx, provider)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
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

	if provider.OrgID == nil || *provider.OrgID != orgID {
		return nil, apperrors.NotFound("Compute provider not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceComputeProviders,
		provider.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return provider, nil
}

func (s *computeProviderService) GetForPlatform(
	ctx context.Context,
	providerID string,
) (*models.ComputeProvider, error) {
	if err := s.permissions.CheckPlatformResourceAccess(
		ctx,
		auth.ResourceComputeProviders,
		auth.ActionRead,
	); err != nil {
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
