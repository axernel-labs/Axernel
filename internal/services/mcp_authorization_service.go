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

type MCPAuthorizationService interface {
	Create(
		ctx context.Context,
		projectID string,
		connectionID string,
		input CreateMCPAuthorizationInput,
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
		ProjectID:    projectID,
		ConnectionID: connectionID,
		Name:         input.Name,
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
			if err := s.createHeaderSecret(txCtx, authorization, input.Headers); err != nil {
				return err
			}
		}

		meta.SetStatusCondition(
			&authorization.Status.Conditions,
			metav1.Condition{
				Type:    models.MCPAuthorizationReadyCondition,
				Status:  metav1.ConditionFalse,
				Reason:  models.MCPAuthorizationReasonVerificationPending,
				Message: "Credentials have not been verified against the MCP server.",
			},
		)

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
		return s.verifyHeaderAuthorization(ctx, authorization)
	case models.MCPAuthenticationOAuth:
		return authorization, nil
	default:
		return nil, apperrors.InvalidRequest("This MCP connection does not support authorization.")
	}
}

func (s *mcpAuthorizationService) Verify(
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
		return s.verifyHeaderAuthorization(ctx, authorization)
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

func (s *mcpAuthorizationService) verifyHeaderAuthorization(
	ctx context.Context,
	authorization *models.MCPAuthorization,
) (*models.MCPAuthorization, error) {
	_, err := s.connections.DiscoverTools(
		ctx,
		authorization.ProjectID,
		authorization.ConnectionID,
		DiscoverMCPToolsInput{
			AuthorizationID: &authorization.ID,
		},
	)

	switch {
	case err == nil:
		setVerificationSucceeded(authorization)
	case apperrors.IsCode(err, apperrors.CodeMCPDiscoveryFailed):
		setVerificationFailed(authorization)
	default:
		return nil, err
	}

	if err := s.authorizationsStore.UpdateStatus(
		ctx,
		authorization.ID,
		authorization.Status,
	); err != nil {
		return nil, err
	}

	return s.authorizationsStore.Get(ctx, authorization.ID)
}

func (s *mcpAuthorizationService) createHeaderSecret(
	ctx context.Context,
	authorization *models.MCPAuthorization,
	headers map[string]string,
) error {
	organisationID, err := s.organisationResolver.OrganisationID(
		ctx,
		authorization.ProjectID,
	)
	if err != nil {
		return err
	}

	secret, err := s.secrets.CreateInternal(
		ctx,
		&organisationID,
		authorization.Name,
		models.SecretData(headers),
	)
	if err != nil {
		return err
	}

	authorization.CredentialSecretID = &secret.ID
	return nil
}

func setVerificationSucceeded(authorization *models.MCPAuthorization) {
	verifiedAt := time.Now().UTC()
	authorization.Status.LastVerifiedAt = &verifiedAt

	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:    models.MCPAuthorizationReadyCondition,
			Status:  metav1.ConditionTrue,
			Reason:  models.MCPAuthorizationReasonDiscoverySucceeded,
			Message: "Successfully connected to the MCP server and listed tools.",
		},
	)
}

func setVerificationFailed(authorization *models.MCPAuthorization) {
	meta.SetStatusCondition(
		&authorization.Status.Conditions,
		metav1.Condition{
			Type:    models.MCPAuthorizationReadyCondition,
			Status:  metav1.ConditionFalse,
			Reason:  models.MCPAuthorizationReasonDiscoveryFailed,
			Message: "Unable to verify credentials through MCP tool discovery.",
		},
	)
}
