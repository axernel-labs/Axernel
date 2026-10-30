package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const providersPath = "/api/providers"

type BaseProvider string

const (
	BaseProviderOpenAI    BaseProvider = "openai"
	BaseProviderAnthropic BaseProvider = "anthropic"
)

type ProviderNetworkConfig struct {
	BaseURL string `json:"base_url"`
}

type CustomProviderConfig struct {
	BaseProviderType BaseProvider `json:"base_provider_type"`
}

type CreateProviderRequest struct {
	ProviderName         string                `json:"provider"`
	NetworkConfig        ProviderNetworkConfig `json:"network_config"`
	CustomProviderConfig CustomProviderConfig  `json:"custom_provider_config"`
}

type Provider struct {
	ProviderName         string                `json:"name"`
	NetworkConfig        ProviderNetworkConfig `json:"network_config"`
	CustomProviderConfig *CustomProviderConfig `json:"custom_provider_config,omitempty"`
}

type listProvidersResponse struct {
	Providers []Provider `json:"providers"`
}

func (c *Client) CreateProvider(ctx context.Context, input CreateProviderRequest) (*Provider, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost provider: %w", err)
	}

	var provider Provider
	if err := c.requestJSON(ctx, http.MethodPost, providersPath, bytes.NewReader(body), &provider); err != nil {
		return nil, err
	}

	return &provider, nil
}

func (c *Client) GetProvider(ctx context.Context, providerName string) (*Provider, error) {
	path := providersPath + "/" + url.PathEscape(providerName)

	var provider Provider
	if err := c.requestJSON(ctx, http.MethodGet, path, nil, &provider); err != nil {
		return nil, err
	}

	return &provider, nil
}

func (c *Client) ListProviders(ctx context.Context) ([]Provider, error) {
	var response listProvidersResponse
	if err := c.requestJSON(ctx, http.MethodGet, providersPath, nil, &response); err != nil {
		return nil, err
	}

	return response.Providers, nil
}
