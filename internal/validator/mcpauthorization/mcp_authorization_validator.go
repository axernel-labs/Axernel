package mcpauthorization

import (
	"context"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type MCPAuthorizationValidatorSpec struct {
	ConnectionsStore     stores.MCPConnectionStore
	OrganisationResolver auth.OrganisationResolver
}

type mcpAuthorizationValidator struct {
	connectionsStore     stores.MCPConnectionStore
	organisationResolver auth.OrganisationResolver
}

func NewMCPAuthorizationValidator(
	spec MCPAuthorizationValidatorSpec,
) validator.MCPAuthorizationValidator {
	return &mcpAuthorizationValidator{
		connectionsStore:     spec.ConnectionsStore,
		organisationResolver: spec.OrganisationResolver,
	}
}

func (v *mcpAuthorizationValidator) Validate(
	ctx context.Context,
	authorization models.MCPAuthorization,
	headers map[string]string,
) error {
	if strings.TrimSpace(authorization.Name) == "" {
		return apperrors.InvalidRequest("MCP authorization name is required.")
	}

	organisationID, err := v.organisationResolver.OrganisationID(
		ctx,
		authorization.ProjectID,
	)
	if err != nil {
		return err
	}

	connection, err := v.connectionsStore.Get(ctx, authorization.ConnectionID)
	if err != nil {
		return err
	}
	if connection.OrgID != organisationID {
		return apperrors.NotFound("MCP connection was not found.")
	}

	return validateCredentials(connection.Authentication, headers)
}

func validateCredentials(
	authentication models.MCPAuthentication,
	headers map[string]string,
) error {
	switch authentication.Type {
	case models.MCPAuthenticationHeaders:
		return validator.ValidateMCPHeaders(authentication.Headers.RequiredHeaders, headers)

	case models.MCPAuthenticationOAuth:
		if len(headers) != 0 {
			return apperrors.InvalidRequest(
				"OAuth authorizations must not include header credentials.",
			)
		}
		return nil

	case models.MCPAuthenticationNone:
		return apperrors.InvalidRequest(
			"This MCP connection does not require authorization.",
		)

	default:
		return apperrors.InvalidRequest("MCP authentication type is unsupported.")
	}
}
