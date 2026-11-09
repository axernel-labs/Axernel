package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
)

type ClientSpec struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// Client exposes generated endpoints through API and adds typed live streams.
type Client struct {
	API *api.APIClient
}

func NewClient(spec ClientSpec) *Client {
	configuration := api.NewConfiguration()
	configuration.Servers = api.ServerConfigurations{{URL: strings.TrimRight(spec.BaseURL, "/")}}
	configuration.HTTPClient = spec.HTTPClient
	if configuration.HTTPClient == nil {
		configuration.HTTPClient = http.DefaultClient
	}
	configuration.AddDefaultHeader("Authorization", "Bearer "+spec.Token)
	return &Client{API: api.NewAPIClient(configuration)}
}

func (c *Client) OpenCheckpoint(ctx context.Context, runID string) (io.ReadCloser, error) {
	configuration := c.API.GetConfig()
	endpoint := configuration.Servers[0].URL + "/internal/v1/runs/" + url.PathEscape(runID) + "/checkpoint"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	for name, value := range configuration.DefaultHeader {
		request.Header.Set(name, value)
	}
	request.Header.Set("Accept", "application/gzip")
	response, err := configuration.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		defer func() { _ = response.Body.Close() }()
		var failure api.APIError
		if err := json.NewDecoder(response.Body).Decode(&failure); err != nil {
			return nil, fmt.Errorf("decode HTTP %d checkpoint error: %w", response.StatusCode, err)
		}
		return nil, &Error{StatusCode: response.StatusCode, Response: failure}
	}
	return response.Body, nil
}
