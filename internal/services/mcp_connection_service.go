package services

import (
	"context"
	"errors"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/mcpclient"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type CreateMCPConnectionParams struct {
	Name              string
	Description       string
	EndpointURL       string
	Transport         models.MCPTransport
	Authentication    models.MCPAuthentication
	OAuthClientSecret *string
}

type MCPConnectionService interface {
	DiscoverTools(
		ctx context.Context,
		projectID string,
		connectionID string,
		input DiscoverMCPToolsInput,
	) ([]mcpclient.Tool, error)
	Create(ctx context.Context, orgID string, params CreateMCPConnectionParams) (*models.MCPConnection, error)
	Get(ctx context.Context, orgID string, connectionID string) (*models.MCPConnection, error)
	List(
		ctx context.Context,
		orgID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.MCPConnection], error)
}

type DiscoverMCPToolsInput struct {
	AuthorizationID *string
	Headers         map[string]string
}

type MCPConnectionServiceSpec struct {
	AuthorizationsStore  stores.MCPAuthorizationStore
	OrganisationResolver auth.OrganisationResolver
	MCPClient            *mcpclient.Client
	PermissionService    auth.PermissionService
	ConnectionsStore     stores.MCPConnectionStore
	SecretService        SecretService
	Validator            validator.MCPConnectionValidator
	AtomicExecutor       stores.AtomicExecutor
}

type mcpConnectionService struct {
	authorizationsStore  stores.MCPAuthorizationStore
	organisationResolver auth.OrganisationResolver
	mcpClient            *mcpclient.Client
	permissions          auth.PermissionService
	connectionsStore     stores.MCPConnectionStore
	secrets              SecretService
	validator            validator.MCPConnectionValidator
	atomicExecutor       stores.AtomicExecutor
}

func NewMCPConnectionService(spec MCPConnectionServiceSpec) MCPConnectionService {
	return &mcpConnectionService{
		authorizationsStore:  spec.AuthorizationsStore,
		organisationResolver: spec.OrganisationResolver,
		mcpClient:            spec.MCPClient,
		permissions:          spec.PermissionService,
		connectionsStore:     spec.ConnectionsStore,
		secrets:              spec.SecretService,
		validator:            spec.Validator,
		atomicExecutor:       spec.AtomicExecutor,
	}
}

func (s *mcpConnectionService) Create(
	ctx context.Context,
	orgID string,
	params CreateMCPConnectionParams,
) (*models.MCPConnection, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		"",
		auth.MCPConnectionCreate,
	); err != nil {
		return nil, err
	}

	if err := s.validator.ValidateClientSecret(params.Authentication, params.OAuthClientSecret); err != nil {
		return nil, err
	}

	connection := &models.MCPConnection{
		OrgID:          orgID,
		Name:           params.Name,
		Description:    params.Description,
		EndpointURL:    params.EndpointURL,
		Transport:      params.Transport,
		Authentication: params.Authentication,
	}

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if params.OAuthClientSecret != nil {
			if err := s.createOAuthClientSecret(txCtx, connection, *params.OAuthClientSecret); err != nil {
				return err
			}
		}

		if err := s.validator.Validate(txCtx, *connection); err != nil {
			return err
		}

		created, err := s.connectionsStore.Create(txCtx, connection)
		if err != nil {
			return err
		}

		connection = created
		return nil
	})
	if err != nil {
		return nil, err
	}

	return connection, nil
}

func (s *mcpConnectionService) Get(
	ctx context.Context,
	orgID string,
	connectionID string,
) (*models.MCPConnection, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	connection, err := s.connectionsStore.Get(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if connection.OrgID != orgID {
		return nil, apperrors.NotFound("MCP connection not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(connection.OrgID),
		connection.ID,
		auth.MCPConnectionRead,
	); err != nil {
		return nil, err
	}

	return connection, nil
}

func (s *mcpConnectionService) List(
	ctx context.Context,
	orgID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.MCPConnection], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	access, err := s.permissions.ListAccess(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceMCPConnections,
	)
	if err != nil {
		return nil, err
	}

	return s.connectionsStore.List(ctx, orgID, access, params)
}

func (s *mcpConnectionService) DiscoverTools(
	ctx context.Context,
	projectID string,
	connectionID string,
	input DiscoverMCPToolsInput,
) ([]mcpclient.Tool, error) {
	connection, err := s.loadConnectionForDiscovery(ctx, projectID, connectionID)
	if err != nil {
		return nil, err
	}

	if err := validateDiscoveryCredentials(connection.Authentication.Type, input); err != nil {
		return nil, err
	}

	switch connection.Authentication.Type {
	case models.MCPAuthenticationNone:
		return s.discoverUpstreamTools(ctx, connection, nil)

	case models.MCPAuthenticationHeaders:
		headers, err := s.resolveDiscoveryHeaders(ctx, projectID, connection, input)
		if err != nil {
			return nil, err
		}

		return s.discoverUpstreamTools(ctx, connection, headers)

	case models.MCPAuthenticationOAuth:
		return nil, apperrors.InvalidRequest("OAuth discovery is not supported yet.")

	default:
		return nil, apperrors.InvalidRequest("MCP authentication type is unsupported.")
	}
}

func (s *mcpConnectionService) loadConnectionForDiscovery(
	ctx context.Context,
	projectID string,
	connectionID string,
) (*models.MCPConnection, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}
	if strings.TrimSpace(connectionID) == "" {
		return nil, apperrors.InvalidRequest("MCP connection ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		connectionID,
		auth.MCPConnectionExecute,
	); err != nil {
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
		return nil, apperrors.NotFound("MCP connection not found.")
	}

	return connection, nil
}

func (s *mcpConnectionService) resolveDiscoveryHeaders(
	ctx context.Context,
	projectID string,
	connection *models.MCPConnection,
	input DiscoverMCPToolsInput,
) (map[string]string, error) {
	headers := input.Headers

	if input.AuthorizationID != nil {
		authorization, err := s.loadAuthorizationForDiscovery(
			ctx,
			projectID,
			connection.ID,
			*input.AuthorizationID,
		)
		if err != nil {
			return nil, err
		}

		if authorization.CredentialSecretID == nil {
			return nil, apperrors.InvalidRequest("MCP authorization has no header credentials.")
		}

		headers, err = s.secrets.ResolveInternalData(
			ctx,
			&connection.OrgID,
			*authorization.CredentialSecretID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := validator.ValidateMCPHeaders(
		connection.Authentication.Headers.RequiredHeaders,
		headers,
	); err != nil {
		return nil, err
	}

	return headers, nil
}

func (s *mcpConnectionService) loadAuthorizationForDiscovery(
	ctx context.Context,
	projectID string,
	connectionID string,
	authorizationID string,
) (*models.MCPAuthorization, error) {
	authorization, err := s.authorizationsStore.Get(ctx, authorizationID)
	if err != nil {
		return nil, err
	}

	if authorization.ProjectID != projectID || authorization.ConnectionID != connectionID {
		return nil, apperrors.NotFound("MCP authorization was not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(authorization.ProjectID),
		authorization.ID,
		auth.MCPAuthorizationExecute,
	); err != nil {
		return nil, err
	}

	return authorization, nil
}

func (s *mcpConnectionService) discoverUpstreamTools(
	ctx context.Context,
	connection *models.MCPConnection,
	headers map[string]string,
) ([]mcpclient.Tool, error) {
	tools, err := s.mcpClient.DiscoverTools(ctx, connection.EndpointURL, headers)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	switch {
	case errors.Is(err, mcpclient.ErrCredentialsRefused) && len(headers) == 0:
		return nil, apperrors.MCPAuthorizationRequired(err)
	case errors.Is(err, mcpclient.ErrCredentialsRefused):
		return nil, apperrors.MCPCredentialsRefused(err)
	case err != nil:
		return nil, apperrors.MCPDiscoveryFailed(err)
	}

	return tools, nil
}

func (s *mcpConnectionService) createOAuthClientSecret(
	ctx context.Context,
	connection *models.MCPConnection,
	value string,
) error {
	secret, err := s.secrets.CreateInternal(
		ctx,
		&connection.OrgID,
		connection.Name,
		models.SecretData{
			models.MCPOAuthClientSecretKey: value,
		},
	)
	if err != nil {
		return err
	}

	oauth := *connection.Authentication.OAuth
	oauth.ClientSecretID = &secret.ID
	connection.Authentication.OAuth = &oauth

	return nil
}

func validateDiscoveryCredentials(
	authenticationType models.MCPAuthenticationType,
	input DiscoverMCPToolsInput,
) error {
	hasAuthorization := input.AuthorizationID != nil
	hasHeaders := input.Headers != nil

	if hasAuthorization && hasHeaders {
		return apperrors.InvalidRequest("Provide either an authorization ID or inline headers.")
	}
	if hasAuthorization && strings.TrimSpace(*input.AuthorizationID) == "" {
		return apperrors.InvalidRequest("MCP authorization ID must not be empty.")
	}

	switch authenticationType {
	case models.MCPAuthenticationNone:
		if hasAuthorization || hasHeaders {
			return apperrors.InvalidRequest("This MCP connection does not accept credentials.")
		}
	case models.MCPAuthenticationHeaders:
		if !hasAuthorization && !hasHeaders {
			return apperrors.InvalidRequest("Provide an authorization ID or inline headers.")
		}
	case models.MCPAuthenticationOAuth:
		if !hasAuthorization {
			return apperrors.InvalidRequest("OAuth discovery requires an authorization ID.")
		}
	}

	return nil
}
