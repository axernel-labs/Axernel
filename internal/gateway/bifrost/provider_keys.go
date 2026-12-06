package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const AllModels = "*"

type CreateProviderKeyRequest struct {
	KeyName string           `json:"name"`
	Value   ProviderKeyValue `json:"value"`
	Models  []string         `json:"models"`
	Weight  float32          `json:"weight"`
}

type UpdateProviderKeyRequest struct {
	KeyName string           `json:"name"`
	Value   ProviderKeyValue `json:"value"`
	Models  []string         `json:"models"`
	Weight  float32          `json:"weight"`
	Enabled bool             `json:"enabled"`
}

type ProviderKeyValue struct {
	Value string `json:"value"`
}

type ProviderKeyResponse struct {
	ID      string   `json:"id"`
	KeyName string   `json:"name"`
	Models  []string `json:"models"`
	Weight  float32  `json:"weight"`
	Enabled bool     `json:"enabled"`
}

type listProviderKeysEnvelope struct {
	Keys []ProviderKeyResponse `json:"keys"`
}

func (c *Client) ListProviderKeys(
	ctx context.Context,
	providerName string,
) ([]ProviderKeyResponse, error) {
	path := providerKeysPath(providerName)

	var response listProviderKeysEnvelope
	if err := c.requestJSON(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	return response.Keys, nil
}

func (c *Client) CreateProviderKey(
	ctx context.Context,
	providerName string,
	input CreateProviderKeyRequest,
) (*ProviderKeyResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost provider key: %w", err)
	}

	path := providerKeysPath(providerName)

	var key ProviderKeyResponse
	if err := c.requestJSON(ctx, http.MethodPost, path, bytes.NewReader(body), &key); err != nil {
		return nil, err
	}

	return &key, nil
}

func (c *Client) GetProviderKey(
	ctx context.Context,
	providerName string,
	keyID string,
) (*ProviderKeyResponse, error) {
	path := providerKeysPath(providerName) + "/" + url.PathEscape(keyID)

	var key ProviderKeyResponse
	if err := c.requestJSON(ctx, http.MethodGet, path, nil, &key); err != nil {
		return nil, err
	}

	return &key, nil
}

func (c *Client) UpdateProviderKey(
	ctx context.Context,
	providerName string,
	keyID string,
	input UpdateProviderKeyRequest,
) (*ProviderKeyResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost provider key update: %w", err)
	}

	path := providerKeysPath(providerName) + "/" + url.PathEscape(keyID)

	var key ProviderKeyResponse
	if err := c.requestJSON(
		ctx,
		http.MethodPut,
		path,
		bytes.NewReader(body),
		&key,
	); err != nil {
		return nil, err
	}

	return &key, nil
}

func providerKeysPath(providerName string) string {
	return providersPath + "/" + url.PathEscape(providerName) + "/keys"
}
