package mcpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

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

	session, err := client.Connect(
		ctx,
		&mcp.StreamableClientTransport{
			Endpoint:             endpointURL,
			HTTPClient:           c.clientWithHeaders(headers),
			DisableStandaloneSSE: true,
		},
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("connect to MCP server: %w", err)
	}
	defer func() { _ = session.Close() }()

	tools := make([]Tool, 0)

	for discovered, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list MCP tools: %w", err)
		}

		tool, err := convertTool(discovered)
		if err != nil {
			return nil, err
		}

		tools = append(tools, tool)
	}

	return tools, nil
}

func (c *Client) clientWithHeaders(headers map[string]string) *http.Client {
	client := *c.httpClient

	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}

	client.Transport = &headerTransport{
		base:    transport,
		headers: maps.Clone(headers),
	}
	client.CheckRedirect = func(
		request *http.Request,
		previous []*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	return &client
}

type headerTransport struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t *headerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())

	for name, value := range t.headers {
		request.Header.Set(name, value)
	}

	return t.base.RoundTrip(request)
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
