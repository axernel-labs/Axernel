package mcpcredentials

import (
	"context"
	"fmt"
	"strings"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator"
)

type MCPCredentialsValidatorSpec struct {
	ConnectionsStore    stores.MCPConnectionStore
	AuthorizationsStore stores.MCPAuthorizationStore
}

type mcpCredentialsValidator struct {
	connectionsStore    stores.MCPConnectionStore
	authorizationsStore stores.MCPAuthorizationStore
}

func NewMCPCredentialsValidator(spec MCPCredentialsValidatorSpec) validator.MCPCredentialsValidator {
	return &mcpCredentialsValidator{
		connectionsStore:    spec.ConnectionsStore,
		authorizationsStore: spec.AuthorizationsStore,
	}
}

func (v *mcpCredentialsValidator) Validate(
	ctx context.Context,
	projectID string,
	agentMCPConnections []models.AgentMCPConnection,
	suppliedCredentials []validator.MCPCredentialsInput,
) error {
	agentConnectionIDsByName := make(map[string]string, len(agentMCPConnections))
	for _, agentConnection := range agentMCPConnections {
		agentConnectionIDsByName[agentConnection.ConnectionName] = agentConnection.ConnectionID
	}

	seenCredentialConnectionNames := make(map[string]struct{}, len(suppliedCredentials))
	for _, credentials := range suppliedCredentials {
		if strings.TrimSpace(credentials.ConnectionName) == "" {
			return apperrors.InvalidRequest("MCP connection name is required.")
		}
		if _, exists := seenCredentialConnectionNames[credentials.ConnectionName]; exists {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Duplicate MCP credentials for %q.", credentials.ConnectionName),
			)
		}
		seenCredentialConnectionNames[credentials.ConnectionName] = struct{}{}

		connectionID, specifiedByAgent := agentConnectionIDsByName[credentials.ConnectionName]
		if !specifiedByAgent {
			return apperrors.InvalidRequest(
				fmt.Sprintf("MCP connection %q is not specified by the agent version.", credentials.ConnectionName),
			)
		}

		connection, err := v.connectionsStore.Get(ctx, connectionID)
		if err != nil {
			return err
		}
		if err := v.validateConnectionCredentials(ctx, projectID, connection, credentials); err != nil {
			return err
		}
	}

	return nil
}

func (v *mcpCredentialsValidator) validateConnectionCredentials(
	ctx context.Context,
	projectID string,
	connection *models.MCPConnection,
	credentials validator.MCPCredentialsInput,
) error {
	hasAuthorization := credentials.AuthorizationID != nil
	hasHeaders := credentials.Headers != nil

	switch connection.Authentication.Type {
	case models.MCPAuthenticationNone:
		return apperrors.InvalidRequest("This MCP connection does not require credentials.")

	case models.MCPAuthenticationHeaders:
		switch {
		case hasAuthorization && hasHeaders:
			return apperrors.InvalidRequest(
				"Provide either an authorization ID or inline headers, not both.",
			)
		case !hasAuthorization && !hasHeaders:
			return apperrors.InvalidRequest(
				"An authorization ID or inline headers is required.",
			)
		case hasHeaders:
			return validator.ValidateMCPHeaders(
				connection.Authentication.Headers.RequiredHeaders,
				credentials.Headers,
			)
		}

	case models.MCPAuthenticationOAuth:
		if !hasAuthorization || hasHeaders {
			return apperrors.InvalidRequest(
				"OAuth connections require an authorization ID and do not accept inline headers.",
			)
		}

	default:
		return apperrors.InvalidRequest("MCP authentication type is unsupported.")
	}

	return v.validateAuthorization(ctx, projectID, connection.ID, *credentials.AuthorizationID)
}

func (v *mcpCredentialsValidator) validateAuthorization(
	ctx context.Context,
	projectID string,
	connectionID string,
	authorizationID string,
) error {
	if strings.TrimSpace(authorizationID) == "" {
		return apperrors.InvalidRequest("MCP authorization ID must not be empty.")
	}

	authorization, err := v.authorizationsStore.Get(ctx, authorizationID)
	if err != nil {
		return err
	}
	if authorization.ProjectID != projectID || authorization.ConnectionID != connectionID {
		return apperrors.NotFound("MCP authorization was not found.")
	}
	if authorization.DeletionTimestamp != nil {
		return apperrors.MCPAuthorizationDeleting(authorization.ID)
	}

	return nil
}
