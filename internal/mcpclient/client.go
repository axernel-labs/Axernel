package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"sync/atomic"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var ErrCredentialsRefused = errors.New("the MCP server refused the credentials")

type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type ClientSpec struct {
	HTTPClient *http.Client
}

type Client struct {
	httpClient *http.Client
}

func NewClient(spec ClientSpec) *Client {
	return &Client{
		httpClient: spec.HTTPClient,
	}
}

func (c *Client) DiscoverTools(
	ctx context.Context,
	endpointURL string,
	headers map[string]string,
) ([]Tool, error) {
	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "axernel",
			Version: "1",
		},
		nil,
	)
	httpClient, transport := c.clientWithHeaders(headers)

	session, err := client.Connect(
		ctx,
		&mcp.StreamableClientTransport{
			Endpoint:             endpointURL,
			HTTPClient:           httpClient,
			DisableStandaloneSSE: true,
		},
		nil,
	)
	if err != nil {
		return nil, transport.wrapError("connect to MCP server", err)
	}
	defer func() { _ = session.Close() }()

	tools := make([]Tool, 0)

	for discovered, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, transport.wrapError("list MCP tools", err)
		}

		tool, err := convertTool(discovered)
		if err != nil {
			return nil, err
		}

		tools = append(tools, tool)
	}

	return tools, nil
}

func (c *Client) clientWithHeaders(headers map[string]string) (*http.Client, *credentialTransport) {
	client := *c.httpClient

	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}

	transport := &credentialTransport{
		base:    base,
		headers: maps.Clone(headers),
	}
	client.Transport = transport
	client.CheckRedirect = func(
		request *http.Request,
		previous []*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	return &client, transport
}

type credentialTransport struct {
	base               http.RoundTripper
	headers            map[string]string
	credentialsRefused atomic.Bool
}

func (t *credentialTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())

	for name, value := range t.headers {
		request.Header.Set(name, value)
	}

	response, err := t.base.RoundTrip(request)
	if err == nil {
		t.credentialsRefused.Store(response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden)
	}
	return response, err
}

func (t *credentialTransport) wrapError(operation string, err error) error {
	if t.credentialsRefused.Load() {
		return fmt.Errorf("%s: %w: %w", operation, ErrCredentialsRefused, err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func convertTool(tool *mcp.Tool) (Tool, error) {
	inputSchema, err := json.Marshal(tool.InputSchema)
	if err != nil {
		return Tool{}, fmt.Errorf(
			"encode input schema for MCP tool %q: %w",
			tool.Name,
			err,
		)
	}

	return Tool{
		Name:        tool.Name,
		Description: tool.Description,
		InputSchema: inputSchema,
	}, nil
}
