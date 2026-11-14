package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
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

type MCPOAuthStatusResponse struct {
	OAuthConfigID string         `json:"id"`
	Status        MCPOAuthStatus `json:"status"`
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
