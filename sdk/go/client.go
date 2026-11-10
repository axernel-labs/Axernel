package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
)

type ClientSpec struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

type Client struct {
	API *api.APIClient
}

type Error struct {
	StatusCode int
	Response   api.APIError
}

func NewClient(spec ClientSpec) *Client {
	configuration := api.NewConfiguration()
	configuration.Servers = api.ServerConfigurations{{URL: strings.TrimRight(spec.BaseURL, "/")}}
	configuration.HTTPClient = spec.HTTPClient
	if configuration.HTTPClient == nil {
		configuration.HTTPClient = http.DefaultClient
	}
	if spec.Token != "" {
		configuration.AddDefaultHeader("Authorization", "Bearer "+spec.Token)
	}
	return &Client{API: api.NewAPIClient(configuration)}
}

func (c *Client) StreamRunEvents(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
	cursor string,
) (*Stream[api.RunEvent], error) {
	body, err := c.openRunStream(ctx, projectID, sessionID, runID, "events", cursor)
	if err != nil {
		return nil, err
	}
	return &Stream[api.RunEvent]{body: body}, nil
}

func (c *Client) StreamRunAudit(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
	cursor string,
) (*Stream[api.AuditRecord], error) {
	body, err := c.openRunStream(ctx, projectID, sessionID, runID, "audit", cursor)
	if err != nil {
		return nil, err
	}
	return &Stream[api.AuditRecord]{body: body}, nil
}

func (e *Error) Error() string {
	return e.Response.Code + ": " + e.Response.Message
}

func (c *Client) openRunStream(
	ctx context.Context,
	projectID string,
	sessionID string,
	runID string,
	streamName string,
	cursor string,
) (io.ReadCloser, error) {
	configuration := c.API.GetConfig()
	endpoint := configuration.Servers[0].URL +
		"/api/v1/projects/" + url.PathEscape(projectID) +
		"/sessions/" + url.PathEscape(sessionID) +
		"/runs/" + url.PathEscape(runID) + "/" + streamName
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	for name, value := range configuration.DefaultHeader {
		request.Header.Set(name, value)
	}
	request.Header.Set("Accept", "text/event-stream")
	if cursor != "" {
		request.Header.Set("Last-Event-ID", cursor)
	}

	response, err := configuration.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		defer func() { _ = response.Body.Close() }()
		var failure api.APIError
		if err := json.NewDecoder(response.Body).Decode(&failure); err != nil {
			return nil, fmt.Errorf("decode HTTP %d stream error: %w", response.StatusCode, err)
		}
		return nil, &Error{StatusCode: response.StatusCode, Response: failure}
	}
	return response.Body, nil
}
