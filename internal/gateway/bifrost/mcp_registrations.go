package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

const (
	mcpRegistrationPath           = "/api/mcp/client"
	mcpRegistrationsPath          = "/api/mcp/clients"
	mcpRegistrationSearchPageSize = 50
)

type MCPConnectionType string

const (
	MCPConnectionHTTP MCPConnectionType = "http"
)

type MCPAuthenticationType string

const (
	MCPAuthenticationNone    MCPAuthenticationType = "none"
	MCPAuthenticationHeaders MCPAuthenticationType = "headers"
	MCPAuthenticationOAuth   MCPAuthenticationType = "oauth"
)

type MCPRegistrationState string

const (
	MCPRegistrationHealthy  MCPRegistrationState = "healthy"
	MCPRegistrationUnstable MCPRegistrationState = "unstable"
	MCPRegistrationError    MCPRegistrationState = "error"
	MCPRegistrationDisabled MCPRegistrationState = "disabled"
)

type CreateMCPRegistrationRequest struct {
	Name           string                        `json:"name"`
	ConnectionType MCPConnectionType             `json:"connection_type"`
	EndpointURL    string                        `json:"connection_string"`
	Authentication MCPAuthenticationType         `json:"auth_type"`
	Headers        map[string]string             `json:"headers"`
	AllowedTools   []string                      `json:"tools_to_execute"`
	AllowByDefault bool                          `json:"allow_by_default"`
	OAuth          *MCPOAuthConfigurationRequest `json:"oauth_config,omitempty"`
}

type MCPRegistrationResponse struct {
	Config      MCPRegistrationReference `json:"config"`
	State       MCPRegistrationState     `json:"state"`
	LastFailure *MCPRegistrationFailure  `json:"last_failure,omitempty"`
}

type MCPRegistrationReference struct {
	ID            string `json:"client_id"`
	Name          string `json:"name"`
	OAuthConfigID string `json:"oauth_config_id,omitempty"`
}

type MCPRegistrationFailure struct {
	Stage   string `json:"stage"`
	Message string `json:"message"`
}

type listMCPRegistrationsEnvelope struct {
	Clients    []MCPRegistrationResponse `json:"clients"`
	TotalCount int                       `json:"total_count"`
}

type mcpRegistrationActionResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func (c *Client) CreateMCPRegistration(
	ctx context.Context,
	input CreateMCPRegistrationRequest,
) error {
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode Bifrost MCP registration: %w", err)
	}

	var response mcpRegistrationActionResponse

	return c.requestJSON(
		ctx,
		http.MethodPost,
		mcpRegistrationPath,
		bytes.NewReader(body),
		&response,
	)
}

func (c *Client) ListMCPRegistrations(
	ctx context.Context,
) ([]MCPRegistrationResponse, error) {
	var response listMCPRegistrationsEnvelope

	if err := c.requestJSON(
		ctx,
		http.MethodGet,
		mcpRegistrationsPath,
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	return response.Clients, nil
}

func (c *Client) FindMCPRegistrationByName(
	ctx context.Context,
	name string,
) (*MCPRegistrationResponse, bool, error) {
	offset := 0

	for {
		page, err := c.searchMCPRegistrations(ctx, name, offset)
		if err != nil {
			return nil, false, err
		}

		for _, registration := range page.Clients {
			if registration.Config.Name == name {
				return &registration, true, nil
			}
		}

		offset += len(page.Clients)
		if len(page.Clients) == 0 || offset >= page.TotalCount {
			return nil, false, nil
		}
	}
}

func (c *Client) FindMCPRegistrationByID(
	ctx context.Context,
	registrationID string,
) (*MCPRegistrationResponse, bool, error) {
	offset := 0
	for {
		page, err := c.searchMCPRegistrations(ctx, "", offset)
		if err != nil {
			return nil, false, err
		}
		for _, registration := range page.Clients {
			if registration.Config.ID == registrationID {
				return &registration, true, nil
			}
		}
		offset += len(page.Clients)
		if len(page.Clients) == 0 || offset >= page.TotalCount {
			return nil, false, nil
		}
	}
}

func (c *Client) RefreshMCPRegistrationTools(
	ctx context.Context,
	registrationID string,
) error {
	path := mcpRegistrationPath + "/" +
		url.PathEscape(registrationID) + "/refresh-tools"

	var response mcpRegistrationActionResponse

	return c.requestJSON(
		ctx,
		http.MethodPost,
		path,
		nil,
		&response,
	)
}

func (c *Client) DeleteMCPRegistration(
	ctx context.Context,
	registrationID string,
) error {
	path := mcpRegistrationPath + "/" + url.PathEscape(registrationID)

	var response mcpRegistrationActionResponse

	return c.requestJSON(
		ctx,
		http.MethodDelete,
		path,
		nil,
		&response,
	)
}

func (c *Client) searchMCPRegistrations(
	ctx context.Context,
	name string,
	offset int,
) (listMCPRegistrationsEnvelope, error) {
	query := url.Values{}
	query.Set("search", name)
	query.Set("limit", strconv.Itoa(mcpRegistrationSearchPageSize))
	query.Set("offset", strconv.Itoa(offset))

	path := mcpRegistrationsPath + "?" + query.Encode()

	var response listMCPRegistrationsEnvelope
	err := c.requestJSON(ctx, http.MethodGet, path, nil, &response)
	return response, err
}
