package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	mcpOAuthClientMetadataPath  = "/api/oauth/client-metadata.json"
	mcpOAuthCallbackPath        = "/api/oauth/callback"
	mcpOAuthCallbackSuccessPath = "/workspace/mcp-registry/oauth-callback"
)

type StartMCPOAuthRequest struct {
	RegistrationName string
	EndpointURL      string
	AllowedTools     []string
	Configuration    MCPOAuthConfigurationRequest
}

type MCPOAuthConfigurationRequest struct {
	ClientID         string   `json:"client_id,omitempty"`
	ClientSecret     string   `json:"client_secret,omitempty"`
	AuthorizationURL string   `json:"authorize_url,omitempty"`
	TokenURL         string   `json:"token_url,omitempty"`
	Scopes           []string `json:"scopes,omitempty"`
}

type MCPOAuthFlowResponse struct {
	OAuthConfigID    string    `json:"oauth_config_id"`
	RegistrationID   string    `json:"mcp_client_id"`
	AuthorizationURL string    `json:"authorize_url"`
	ExpiresAt        time.Time `json:"expires_at"`
}

type MCPOAuthStatus string

const (
	MCPOAuthPending    MCPOAuthStatus = "pending"
	MCPOAuthAuthorized MCPOAuthStatus = "authorized"
	MCPOAuthFailed     MCPOAuthStatus = "failed"
)

type MCPOAuthCallbackResult string

const (
	MCPOAuthCallbackSucceeded MCPOAuthCallbackResult = "succeeded"
	MCPOAuthCallbackFailed    MCPOAuthCallbackResult = "failed"
)

type MCPOAuthStatusResponse struct {
	OAuthConfigID string         `json:"id"`
	Status        MCPOAuthStatus `json:"status"`
}

func (c *Client) GetMCPOAuthClientMetadata(ctx context.Context) (json.RawMessage, error) {
	var document json.RawMessage
	err := c.requestJSON(ctx, http.MethodGet, mcpOAuthClientMetadataPath, nil, &document)
	return document, err
}

// The query carries the authorization code and state, so no error returned here may include the request URL.
func (c *Client) ForwardMCPOAuthCallback(ctx context.Context, rawQuery string) (MCPOAuthCallbackResult, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.adminURL+mcpOAuthCallbackPath+"?"+rawQuery, nil)
	if err != nil {
		return "", errors.New("create Bifrost OAuth callback request")
	}
	response, err := c.withoutRedirects().Do(request)
	if err != nil {
		var urlError *url.Error
		if errors.As(err, &urlError) {
			err = urlError.Err
		}
		return "", fmt.Errorf("forward OAuth callback to Bifrost: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusFound {
		return "", decodeAPIError(http.MethodGet, mcpOAuthCallbackPath, response)
	}
	return mcpOAuthCallbackResult(response), nil
}

func mcpOAuthCallbackResult(response *http.Response) MCPOAuthCallbackResult {
	location, err := response.Location()
	if err != nil {
		return MCPOAuthCallbackFailed
	}
	if location.Path == mcpOAuthCallbackSuccessPath && location.Query().Get("status") == "success" {
		return MCPOAuthCallbackSucceeded
	}
	return MCPOAuthCallbackFailed
}

func (c *Client) withoutRedirects() *http.Client {
	client := *c.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

func (c *Client) StartMCPOAuth(
	ctx context.Context,
	input StartMCPOAuthRequest,
) (*MCPOAuthFlowResponse, error) {
	request := CreateMCPRegistrationRequest{
		Name:           input.RegistrationName,
		ConnectionType: MCPConnectionHTTP,
		EndpointURL:    input.EndpointURL,
		Authentication: MCPAuthenticationOAuth,
		AllowedTools:   input.AllowedTools,
		AllowByDefault: false,
		OAuth:          &input.Configuration,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode MCP OAuth request: %w", err)
	}

	var response MCPOAuthFlowResponse
	if err := c.requestJSON(
		ctx,
		http.MethodPost,
		mcpRegistrationPath,
		bytes.NewReader(body),
		&response,
	); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) GetMCPOAuthStatus(
	ctx context.Context,
	oauthConfigID string,
) (*MCPOAuthStatusResponse, error) {
	path := "/api/oauth/config/" + url.PathEscape(oauthConfigID) + "/status"

	var response MCPOAuthStatusResponse
	if err := c.requestJSON(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) CompleteMCPOAuth(
	ctx context.Context,
	oauthConfigID string,
) error {
	path := mcpRegistrationPath + "/" + url.PathEscape(oauthConfigID) + "/complete-oauth"

	var response mcpRegistrationActionResponse

	return c.requestJSON(
		ctx,
		http.MethodPost,
		path,
		nil,
		&response,
	)
}

func (c *Client) CancelPendingAuthorization(
	ctx context.Context,
	oauthConfigID string,
) (completed bool, err error) {
	return false, nil
}

func (c *Client) DeleteConnectedAuthorization(
	ctx context.Context,
	registrationID string,
) (completed bool, err error) {
	registration, found, err := c.FindMCPRegistrationByID(ctx, registrationID)
	if err != nil {
		return false, err
	}
	if !found {
		return true, nil
	}
	if registration.Config.OAuthConfigID == "" {
		return false, fmt.Errorf("MCP registration %q has no OAuth configuration ID", registrationID)
	}

	if err := c.revokeOAuthToken(ctx, registration.Config.OAuthConfigID); err != nil {
		return false, err
	}
	if err := c.DeleteMCPRegistration(ctx, registrationID); err != nil && !IsNotFound(err) {
		return false, err
	}
	return true, nil
}

func (c *Client) revokeOAuthToken(ctx context.Context, oauthConfigID string) error {
	path := "/api/oauth/config/" + url.PathEscape(oauthConfigID)
	var response mcpRegistrationActionResponse
	err := c.requestJSON(ctx, http.MethodDelete, path, nil, &response)
	if oauthTokenAlreadyRevoked(err, path) {
		return nil
	}
	return err
}

// this is a hack to handle the case where the OAuth token has already been revoked.
// bifrost returns 500 with this error. We match with the error message to handle this case.
// Hacky xD
func oauthTokenAlreadyRevoked(err error, revocationPath string) bool {
	var apiError *APIError
	if !errors.As(err, &apiError) {
		return false
	}
	return apiError.Method == http.MethodDelete &&
		apiError.Path == revocationPath &&
		apiError.StatusCode == http.StatusInternalServerError &&
		apiError.upstreamMessage == "Failed to revoke OAuth token: no token linked to oauth config"
}
