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

type CreateProviderRequest struct {
	ProviderName         string                `json:"provider"`
	NetworkConfig        ProviderNetworkConfig `json:"network_config"`
	CustomProviderConfig CustomProviderConfig  `json:"custom_provider_config"`
	IgnoreProviderCost   bool                  `json:"ignore_provider_cost"`
}

type ProviderNetworkConfig struct {
	BaseURL             string `json:"base_url"`
	AllowPrivateNetwork bool   `json:"allow_private_network"`
}

type CustomProviderConfig struct {
	BaseProviderType BaseProvider `json:"base_provider_type"`
}

type ProviderResponse struct {
	ProviderName         string                `json:"name"`
	NetworkConfig        ProviderNetworkConfig `json:"network_config"`
	CustomProviderConfig *CustomProviderConfig `json:"custom_provider_config,omitempty"`
	IgnoreProviderCost   bool                  `json:"ignore_provider_cost"`
}

type listProvidersEnvelope struct {
	Providers []ProviderResponse `json:"providers"`
}

func (c *Client) CreateProvider(ctx context.Context, input CreateProviderRequest) (*ProviderResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost provider: %w", err)
	}

	var provider ProviderResponse
	if err := c.requestJSON(ctx, http.MethodPost, providersPath, bytes.NewReader(body), &provider); err != nil {
		return nil, err
	}

	return &provider, nil
}

func (c *Client) GetProvider(ctx context.Context, providerName string) (*ProviderResponse, error) {
	path := providersPath + "/" + url.PathEscape(providerName)

	var provider ProviderResponse
	if err := c.requestJSON(ctx, http.MethodGet, path, nil, &provider); err != nil {
		return nil, err
	}

	return &provider, nil
}

func (c *Client) ListProviders(ctx context.Context) ([]ProviderResponse, error) {
	var response listProvidersEnvelope
	if err := c.requestJSON(ctx, http.MethodGet, providersPath, nil, &response); err != nil {
		return nil, err
	}

	return response.Providers, nil
}

func (c *Client) DeleteProvider(ctx context.Context, providerName string) error {
	path := providersPath + "/" + url.PathEscape(providerName)

	var response ProviderResponse
	return c.requestJSON(ctx, http.MethodDelete, path, nil, &response)
}
