package services

import (
	"context"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type CreateMCPAuthorizationInput struct {
	Name    string
	Headers map[string]string
}

type headerVerificationSnapshot struct {
	Authorization *models.MCPAuthorization
	Headers       models.SecretData
}

type MCPAuthorizationService interface {
	Create(
		ctx context.Context,
		projectID string,
		connectionID string,
		input CreateMCPAuthorizationInput,
	) (*models.MCPAuthorization, error)

	ReplaceHeaders(
		ctx context.Context,
		projectID string,
		authorizationID string,
		headers map[string]string,
	) (*models.MCPAuthorization, error)

	Verify(
		ctx context.Context,
		projectID string,
		authorizationID string,
	) (*models.MCPAuthorization, error)

	Get(
		ctx context.Context,
		projectID string,
		authorizationID string,
	) (*models.MCPAuthorization, error)

	List(
		ctx context.Context,
		projectID string,
		connectionID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.MCPAuthorization], error)
}

type MCPAuthorizationServiceSpec struct {
	PermissionService    auth.PermissionService
	AuthorizationsStore  stores.MCPAuthorizationStore
	ConnectionsStore     stores.MCPConnectionStore
	ConnectionService    MCPConnectionService
	OrganisationResolver auth.OrganisationResolver
	SecretService        SecretService
	Validator            validator.MCPAuthorizationValidator
	AtomicExecutor       stores.AtomicExecutor
}

type mcpAuthorizationService struct {
	permissions          auth.PermissionService
	authorizationsStore  stores.MCPAuthorizationStore
	connectionsStore     stores.MCPConnectionStore
	connections          MCPConnectionService
	organisationResolver auth.OrganisationResolver
	secrets              SecretService
	validator            validator.MCPAuthorizationValidator
	atomicExecutor       stores.AtomicExecutor
}

func NewMCPAuthorizationService(
	spec MCPAuthorizationServiceSpec,
) MCPAuthorizationService {
	return &mcpAuthorizationService{
		permissions:          spec.PermissionService,
		authorizationsStore:  spec.AuthorizationsStore,
		connectionsStore:     spec.ConnectionsStore,
		connections:          spec.ConnectionService,
		organisationResolver: spec.OrganisationResolver,
		secrets:              spec.SecretService,
		validator:            spec.Validator,
		atomicExecutor:       spec.AtomicExecutor,
	}
}

func (s *mcpAuthorizationService) Create(
	ctx context.Context,
	projectID string,
	connectionID string,
	input CreateMCPAuthorizationInput,
) (*models.MCPAuthorization, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(connectionID) == "" {
		return nil, apperrors.InvalidRequest("MCP connection ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceMCPAuthorizations,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	authorization := &models.MCPAuthorization{
		ProjectID:          projectID,
		ConnectionID:       connectionID,
		Name:               input.Name,
		CredentialRevision: 1,
	}
	var connection *models.MCPConnection

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.validator.Validate(txCtx, *authorization, input.Headers); err != nil {
			return err
		}

		var err error
		connection, err = s.connectionsStore.Get(txCtx, connectionID)
		if err != nil {
			return err
		}

		if connection.Authentication.Type == models.MCPAuthenticationHeaders {
			secret, err := s.createHeaderSecret(txCtx, authorization, input.Headers)
			if err != nil {
				return err
			}
			authorization.CredentialSecretID = &secret.ID
		}

		setVerificationPending(authorization)

		created, err := s.authorizationsStore.Create(txCtx, authorization)
		if err != nil {
			return err
		}

		authorization = created
		return nil
	})
	if err != nil {
		return nil, err
	}

	switch connection.Authentication.Type {
	case models.MCPAuthenticationHeaders:
		return s.verifyHeaderAuthorization(ctx, authorization.ID)
	case models.MCPAuthenticationOAuth:
		return authorization, nil
	default:
		return nil, apperrors.InvalidRequest("This MCP connection does not support authorization.")
	}
}

func (s *mcpAuthorizationService) ReplaceHeaders(
	ctx context.Context,
	projectID string,
	authorizationID string,
	headers map[string]string,
) (*models.MCPAuthorization, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(authorizationID) == "" {
		return nil, apperrors.InvalidRequest("MCP authorization ID is required.")
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		authorization, err := s.authorizationsStore.GetForUpdate(txCtx, authorizationID)
		if err != nil {
			return err
		}
		if authorization.ProjectID != projectID {
			return apperrors.NotFound("MCP authorization was not found.")
		}

		if err := s.checkHeaderReplacementPermissions(txCtx, authorization); err != nil {
			return err
		}

		connection, err := s.connectionsStore.Get(txCtx, authorization.ConnectionID)
		if err != nil {
			return err
		}
		if err := s.validateHeaderReplacement(txCtx, authorization, connection, headers); err != nil {
			return err
		}

		if err := s.secrets.UpdateInternal(
			txCtx,
			&connection.OrgID,
			*authorization.CredentialSecretID,
			models.SecretData(headers),
		); err != nil {
			return err
		}

		authorization.CredentialRevision++
		setVerificationPending(authorization)

		// safe coz we hold the lock on this mcp authorisation row.
		return s.authorizationsStore.UpdateCredentialRevisionAndStatus(txCtx, authorization)
	})
	if err != nil {
		return nil, err
	}

	return s.verifyHeaderAuthorization(ctx, authorizationID)
}

func (s *mcpAuthorizationService) Verify(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	authorization, err := s.getAuthorizationForProject(ctx, projectID, authorizationID)
	if err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		auth.ResourceMCPAuthorizations,
		authorization.ID,
		auth.ActionExecute,
	); err != nil {
		return nil, err
	}

	connection, err := s.connectionsStore.Get(ctx, authorization.ConnectionID)
	if err != nil {
		return nil, err
	}
	switch connection.Authentication.Type {
	case models.MCPAuthenticationHeaders:
		return s.verifyHeaderAuthorization(ctx, authorization.ID)
	case models.MCPAuthenticationOAuth:
		return nil, apperrors.InvalidRequest(
			"OAuth verification is not supported yet. OAuth authorization requires the connect flow.",
		)
	default:
		return nil, apperrors.InvalidRequest("This MCP connection does not support authorization.")
	}
}

func (s *mcpAuthorizationService) Get(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	authorization, err := s.getAuthorizationForProject(ctx, projectID, authorizationID)
	if err != nil {
		return nil, err
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		auth.ResourceMCPAuthorizations,
		authorization.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return authorization, nil
}

func (s *mcpAuthorizationService) List(
	ctx context.Context,
	projectID string,
	connectionID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.MCPAuthorization], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(connectionID) == "" {
		return nil, apperrors.InvalidRequest("MCP connection ID is required.")
	}

	access, err := s.permissions.ListAccess(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceMCPAuthorizations,
	)
	if err != nil {
		return nil, err
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	connection, err := s.connectionsStore.Get(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if connection.OrgID != organisationID {
		return nil, apperrors.NotFound("MCP connection was not found.")
	}

	return s.authorizationsStore.List(
		ctx,
		projectID,
		connectionID,
		access,
		params,
	)
}

func (s *mcpAuthorizationService) getAuthorizationForProject(
	ctx context.Context,
	projectID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(authorizationID) == "" {
		return nil, apperrors.InvalidRequest("MCP authorization ID is required.")
	}

	authorization, err := s.authorizationsStore.Get(ctx, authorizationID)
	if err != nil {
		return nil, err
	}
	if authorization.ProjectID != projectID {
		return nil, apperrors.NotFound("MCP authorization was not found.")
	}

	return authorization, nil
}

func (s *mcpAuthorizationService) validateHeaderReplacement(
	ctx context.Context,
	authorization *models.MCPAuthorization,
	connection *models.MCPConnection,
	headers map[string]string,
) error {
	if connection.Authentication.Type != models.MCPAuthenticationHeaders {
		return apperrors.InvalidRequest("Only header-based MCP authorizations support credential replacement.")
	}
	if err := s.validator.Validate(ctx, *authorization, headers); err != nil {
		return err
	}
	if authorization.CredentialSecretID == nil {
		return apperrors.InvalidRequest("MCP authorization has no credential secret.")
	}

	return nil
}

func (s *mcpAuthorizationService) verifyHeaderAuthorization(
	ctx context.Context,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	snapshot, err := s.loadHeaderVerificationSnapshot(ctx, authorizationID)
	if err != nil {
		return nil, err
	}

	authorization := snapshot.Authorization
	discoveryInput := DiscoverMCPToolsInput{Headers: snapshot.Headers}
	_, discoveryErr := s.connections.DiscoverTools(
		ctx,
		authorization.ProjectID,
		authorization.ConnectionID,
		discoveryInput,
	)

	switch {
	case discoveryErr == nil:
		setVerificationSucceeded(authorization)
	case apperrors.IsCode(discoveryErr, apperrors.CodeMCPDiscoveryFailed):
		setVerificationFailed(authorization)
	default:
		return nil, discoveryErr
	}

	if _, err := s.authorizationsStore.UpdateStatusForCredentialRevision(
		ctx,
		authorization.ID,
		authorization.CredentialRevision,
		authorization.Status,
	); err != nil {
		return nil, err
	}

	return s.authorizationsStore.Get(ctx, authorization.ID)
}

func (s *mcpAuthorizationService) checkHeaderReplacementPermissions(
	ctx context.Context,
	authorization *models.MCPAuthorization,
) error {
	for _, action := range []auth.Action{auth.ActionWrite, auth.ActionExecute} {
		if err := s.permissions.Check(
			ctx,
			auth.ProjectScope(authorization.ProjectID),
			auth.ResourceMCPAuthorizations,
			authorization.ID,
			action,
		); err != nil {
			return err
		}
	}

	return s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		auth.ResourceMCPConnections,
		authorization.ConnectionID,
		auth.ActionExecute,
	)
}

func (s *mcpAuthorizationService) loadHeaderVerificationSnapshot(
	ctx context.Context,
	authorizationID string,
) (*headerVerificationSnapshot, error) {
	var authorization *models.MCPAuthorization
	var headers models.SecretData

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		authorization, err = s.authorizationsStore.GetForUpdate(txCtx, authorizationID)
		if err != nil {
			return err
		}

		if err := s.permissions.Check(
			txCtx,
			auth.ProjectScope(authorization.ProjectID),
			auth.ResourceMCPAuthorizations,
			authorization.ID,
			auth.ActionExecute,
		); err != nil {
			return err
		}
		if authorization.CredentialSecretID == nil {
			return apperrors.InvalidRequest("MCP authorization has no header credentials.")
		}

		organisationID, err := s.organisationResolver.OrganisationID(txCtx, authorization.ProjectID)
		if err != nil {
			return err
		}

		headers, err = s.secrets.ResolveInternalData(
			txCtx,
			&organisationID,
			*authorization.CredentialSecretID,
		)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &headerVerificationSnapshot{
		Authorization: authorization,
		Headers:       headers,
	}, nil
}

func (s *mcpAuthorizationService) createHeaderSecret(
	ctx context.Context,
	authorization *models.MCPAuthorization,
	headers map[string]string,
) (*models.Secret, error) {
	organisationID, err := s.organisationResolver.OrganisationID(
		ctx,
		authorization.ProjectID,
	)
	if err != nil {
		return nil, err
	}

	return s.secrets.CreateInternal(
		ctx,
		&organisationID,
		authorization.Name,
		models.SecretData(headers),
	)
}

func setVerificationPending(authorization *models.MCPAuthorization) {
	authorization.Status.LastVerifiedAt = nil

	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: authorization.CredentialRevision,
			Reason:             models.MCPAuthorizationReasonVerificationPending,
			Message:            "Credentials have not been verified against the MCP server.",
		},
	)
}

func setVerificationSucceeded(authorization *models.MCPAuthorization) {
	verifiedAt := time.Now().UTC()
	authorization.Status.LastVerifiedAt = &verifiedAt

	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			ObservedGeneration: authorization.CredentialRevision,
			Status:             metav1.ConditionTrue,
			Reason:             models.MCPAuthorizationReasonDiscoverySucceeded,
			Message:            "Successfully connected to the MCP server and listed tools.",
		},
	)
}

func setVerificationFailed(authorization *models.MCPAuthorization) {
	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:               models.MCPAuthorizationReadyCondition,
			ObservedGeneration: authorization.CredentialRevision,
			Status:             metav1.ConditionFalse,
			Reason:             models.MCPAuthorizationReasonDiscoveryFailed,
			Message:            "Unable to verify credentials through MCP tool discovery.",
		},
	)
}
