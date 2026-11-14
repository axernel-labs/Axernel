package bifrost

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ClientSpec struct {
	AdminURL      string
	AdminUsername string
	AdminPassword string
	HTTPClient    *http.Client
}

type Client struct {
	adminURL      string
	adminUsername string
	adminPassword string
	httpClient    *http.Client
}

func NewClient(spec ClientSpec) *Client {
	return &Client{
		adminURL:      strings.TrimRight(spec.AdminURL, "/"),
		adminUsername: spec.AdminUsername,
		adminPassword: spec.AdminPassword,
		httpClient:    spec.HTTPClient,
	}
}

func (c *Client) requestJSON(
	ctx context.Context,
	method string,
	path string,
	body io.Reader,
	destination any,
) error {
	request, err := http.NewRequestWithContext(ctx, method, c.adminURL+path, body)
	if err != nil {
		return fmt.Errorf("create Bifrost request: %w", err)
	}

	request.SetBasicAuth(c.adminUsername, c.adminPassword)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send Bifrost request: %w", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		return &APIError{
			Method:     request.Method,
			Path:       path,
			StatusCode: response.StatusCode,
		}
	}

	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		return fmt.Errorf("decode Bifrost response: %w", err)
	}

	return nil
}
