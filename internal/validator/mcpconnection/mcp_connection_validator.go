package mcpconnection

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	"golang.org/x/net/http/httpguts"
)

type MCPConnectionValidatorSpec struct {
	OrganisationSecretsStore stores.OrganisationSecretStore
}

type mcpConnectionValidator struct {
	organisationSecretsStore stores.OrganisationSecretStore
}

func NewMCPConnectionValidator(spec MCPConnectionValidatorSpec) validator.MCPConnectionValidator {
	return &mcpConnectionValidator{organisationSecretsStore: spec.OrganisationSecretsStore}
}

func (v *mcpConnectionValidator) Validate(ctx context.Context, connection models.MCPConnection) error {
	if strings.TrimSpace(connection.Name) == "" {
		return apperrors.InvalidRequest("MCP connection name is required.")
	}
	if connection.Transport != models.MCPTransportStreamableHTTP {
		return apperrors.InvalidRequest("MCP transport is unsupported.")
	}
	if err := validateURL(connection.EndpointURL, "MCP endpoint URL"); err != nil {
		return err
	}
	if err := validateAuthentication(connection.Authentication); err != nil {
		return err
	}
	return v.validateOAuthClientSecret(ctx, connection)
}

func (v *mcpConnectionValidator) validateOAuthClientSecret(ctx context.Context, connection models.MCPConnection) error {
	oauth := connection.Authentication.OAuth
	if oauth == nil || oauth.ClientSecretID == nil {
		return nil
	}

	secret, err := v.organisationSecretsStore.Get(ctx, *oauth.ClientSecretID)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return apperrors.NotFound("OAuth client secret was not found.")
		}
		return fmt.Errorf("load OAuth client secret: %w", err)
	}
	if !secret.Internal || secret.OrgID == nil || *secret.OrgID != connection.OrgID {
		return apperrors.NotFound("OAuth client secret was not found.")
	}
	if !slices.Contains(secret.Keys, models.MCPOAuthClientSecretKey) {
		return apperrors.InvalidRequest("OAuth client secret must contain a client_secret field.")
	}
	return nil
}

func (v *mcpConnectionValidator) ValidateClientSecret(
	authentication models.MCPAuthentication,
	clientSecret *string,
) error {
	if clientSecret == nil {
		return nil
	}

	switch {
	case strings.TrimSpace(*clientSecret) == "":
		return apperrors.InvalidRequest("OAuth client secret must not be empty.")
	case authentication.Type != models.MCPAuthenticationOAuth || authentication.OAuth == nil:
		return apperrors.InvalidRequest("An OAuth client secret requires OAuth configuration.")
	case strings.TrimSpace(authentication.OAuth.ClientID) == "":
		return apperrors.InvalidRequest("OAuth client secret requires a client ID.")
	case authentication.OAuth.ClientSecretID != nil:
		return apperrors.InvalidRequest("Provide either an OAuth client secret or an existing secret reference.")
	default:
		return nil
	}
}

func validateAuthentication(authentication models.MCPAuthentication) error {
	switch authentication.Type {
	case models.MCPAuthenticationNone:
		if authentication.Headers != nil || authentication.OAuth != nil {
			return apperrors.InvalidRequest(
				"Unauthenticated MCP connections must not include authentication configuration.",
			)
		}
		return nil
	case models.MCPAuthenticationHeaders:
		if authentication.Headers == nil || authentication.OAuth != nil {
			return apperrors.InvalidRequest("Header authentication requires only header configuration.")
		}
		return validateHeaders(*authentication.Headers)
	case models.MCPAuthenticationOAuth:
		if authentication.Headers != nil {
			return apperrors.InvalidRequest("OAuth authentication must not include header configuration.")
		}
		if authentication.OAuth == nil {
			return nil
		}
		return validateOAuth(*authentication.OAuth)
	default:
		return apperrors.InvalidRequest("MCP authentication type is unsupported.")
	}
}

func validateHeaders(authentication models.MCPHeaderAuthentication) error {
	if len(authentication.RequiredHeaders) == 0 {
		return apperrors.InvalidRequest("Header authentication requires at least one header name.")
	}

	seen := make(map[string]struct{}, len(authentication.RequiredHeaders))
	for _, name := range authentication.RequiredHeaders {
		if !httpguts.ValidHeaderFieldName(name) {
			return apperrors.InvalidRequest(fmt.Sprintf("MCP header name %q is invalid.", name))
		}
		normalized := strings.ToLower(name)
		if _, exists := seen[normalized]; exists {
			return apperrors.InvalidRequest(fmt.Sprintf("MCP header name %q is duplicated.", name))
		}
		seen[normalized] = struct{}{}
	}
	return nil
}

func validateOAuth(configuration models.MCPOAuthConfiguration) error {
	if configuration.ClientSecretID != nil {
		if strings.TrimSpace(*configuration.ClientSecretID) == "" {
			return apperrors.InvalidRequest("OAuth client secret ID must not be empty.")
		}
		if strings.TrimSpace(configuration.ClientID) == "" {
			return apperrors.InvalidRequest("OAuth client secret requires a client ID.")
		}
	}
	if configuration.AuthorizationURL != "" {
		if err := validateURL(configuration.AuthorizationURL, "OAuth authorization URL"); err != nil {
			return err
		}
	}
	if configuration.TokenURL != "" {
		return validateURL(configuration.TokenURL, "OAuth token URL")
	}
	return nil
}

func validateURL(value string, field string) error {
	address, err := url.Parse(value)
	if err != nil {
		return apperrors.InvalidRequest(fmt.Sprintf("%s must be an absolute HTTP or HTTPS URL.", field))
	}
	if (address.Scheme != "http" && address.Scheme != "https") ||
		address.Hostname() == "" || address.User != nil || address.Fragment != "" {
		return apperrors.InvalidRequest(fmt.Sprintf(
			"%s must use HTTP or HTTPS without embedded credentials or a fragment.", field,
		))
	}
	return nil
}
