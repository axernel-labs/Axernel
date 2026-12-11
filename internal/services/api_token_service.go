package services

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/auth/policy"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type APITokenService interface {
	Create(ctx context.Context, organisationID string, input CreateAPITokenInput) (*CreatedAPIToken, error)
	CreateForCLILogin(ctx context.Context, approval models.CLILoginApproval) (*CreatedAPIToken, error)
	List(
		ctx context.Context, organisationID string, params stores.ListParams,
	) (*stores.PaginatedResult[models.APIToken], error)
	Revoke(ctx context.Context, organisationID, tokenID string) error
	ListGrantable(ctx context.Context) (policy.TokenGrants, error)
}

type CreateAPITokenInput struct {
	Name               string
	ExpiresAt          *time.Time
	ProjectIDs         []string
	ProjectGrants      []auth.Permission
	OrganisationGrants []auth.Permission
}

type CreatedAPIToken struct {
	Token  *models.APIToken
	Secret string
}

type APITokenServiceSpec struct {
	APITokens               stores.APITokenStore
	Organisations           stores.OrganisationStore
	OrganisationMemberships stores.OrganisationMembershipStore
	Validator               validator.APITokenValidator
	PermissionService       auth.PermissionService
	AtomicExecutor          stores.AtomicExecutor
}

type apiTokenService struct {
	apiTokens               stores.APITokenStore
	organisations           stores.OrganisationStore
	organisationMemberships stores.OrganisationMembershipStore
	validator               validator.APITokenValidator
	permissions             auth.PermissionService
	atomicExecutor          stores.AtomicExecutor
}

func NewAPITokenService(spec APITokenServiceSpec) APITokenService {
	return &apiTokenService{
		apiTokens:               spec.APITokens,
		organisations:           spec.Organisations,
		organisationMemberships: spec.OrganisationMemberships,
		validator:               spec.Validator,
		permissions:             spec.PermissionService,
		atomicExecutor:          spec.AtomicExecutor,
	}
}

func (s *apiTokenService) Create(
	ctx context.Context, organisationID string, input CreateAPITokenInput,
) (*CreatedAPIToken, error) {
	identity, err := auth.RequireSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), "", auth.PersonalTokenCreate); err != nil {
		return nil, err
	}
	return s.createForOwner(ctx, organisationID, identity.Principal.ID, input)
}

func (s *apiTokenService) CreateForCLILogin(
	ctx context.Context, approval models.CLILoginApproval,
) (*CreatedAPIToken, error) {
	scope := approval.Scope
	allowed, err := s.permissions.RoleAllowsForPrincipal(
		ctx, userPrincipal(approval.UserID), auth.OrganisationScope(scope.OrganisationID), auth.PersonalTokenCreate,
	)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, apperrors.Forbidden("Token owner can no longer create personal API tokens.")
	}
	expiresAt := time.Now().UTC().Add(cliLoginTokenLifetime)
	return s.createForOwner(ctx, scope.OrganisationID, approval.UserID, CreateAPITokenInput{
		Name:               cliLoginTokenName,
		ProjectIDs:         scope.ProjectIDs,
		ProjectGrants:      scope.ProjectGrants,
		OrganisationGrants: scope.OrganisationGrants,
		ExpiresAt:          &expiresAt,
	})
}

func (s *apiTokenService) createForOwner(
	ctx context.Context, organisationID, ownerUserID string, input CreateAPITokenInput,
) (*CreatedAPIToken, error) {
	token := &models.APIToken{
		OrgID:              organisationID,
		OwnerUserID:        ownerUserID,
		Name:               strings.TrimSpace(input.Name),
		ProjectGrants:      uniquePermissions(input.ProjectGrants),
		OrganisationGrants: uniquePermissions(input.OrganisationGrants),
		ProjectScopes:      projectScopeRows(input.ProjectIDs),
		ExpiresAt:          input.ExpiresAt,
	}
	if err := s.validator.Validate(ctx, *token); err != nil {
		return nil, err
	}
	secret := auth.NewAPITokenSecret()
	token.SecretHash = auth.HashAPITokenSecret(secret)
	token.DisplayPrefix = auth.APITokenDisplayPrefix(secret)

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.organisations.GetForUpdate(txCtx, organisationID); err != nil {
			return err
		}
		if _, err := s.organisationMemberships.Get(txCtx, organisationID, token.OwnerUserID); err != nil {
			return err
		}
		return s.apiTokens.Create(txCtx, token)
	})
	if err != nil {
		return nil, err
	}
	return &CreatedAPIToken{Token: token, Secret: secret}, nil
}

func (s *apiTokenService) List(
	ctx context.Context, organisationID string, params stores.ListParams,
) (*stores.PaginatedResult[models.APIToken], error) {
	identity, err := auth.RequireSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), "", auth.PersonalTokenList); err != nil {
		return nil, err
	}
	return s.apiTokens.ListForOwner(ctx, organisationID, identity.Principal.ID, params)
}

func (s *apiTokenService) Revoke(ctx context.Context, organisationID, tokenID string) error {
	identity, err := auth.RequireSession(ctx)
	if err != nil {
		return err
	}
	if err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), tokenID, auth.PersonalTokenRevoke); err != nil {
		return err
	}
	return s.apiTokens.RevokeForOwner(ctx, organisationID, identity.Principal.ID, tokenID, time.Now().UTC())
}

func (s *apiTokenService) ListGrantable(ctx context.Context) (policy.TokenGrants, error) {
	if _, err := auth.RequireIdentity(ctx); err != nil {
		return policy.TokenGrants{}, err
	}
	return policy.GrantableToTokens(), nil
}

func projectScopeRows(projectIDs []string) []models.APITokenProjectScope {
	uniqueProjectIDs := slices.Compact(slices.Sorted(slices.Values(projectIDs)))
	scopes := make([]models.APITokenProjectScope, 0, len(uniqueProjectIDs))
	for _, projectID := range uniqueProjectIDs {
		scopes = append(scopes, models.APITokenProjectScope{ProjectID: projectID})
	}
	return scopes
}

func uniquePermissions(permissions []auth.Permission) []auth.Permission {
	unique := make([]auth.Permission, 0, len(permissions))
	for _, permission := range permissions {
		if !slices.Contains(unique, permission) {
			unique = append(unique, permission)
		}
	}
	return unique
}
