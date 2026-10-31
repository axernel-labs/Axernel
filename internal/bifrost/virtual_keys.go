package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const virtualKeysPath = "/api/governance/virtual-keys"

type VirtualKeyProviderAccess struct {
	ProviderName   string   `json:"provider"`
	AllowedModels  []string `json:"allowed_models"`
	ProviderKeyIDs []string `json:"key_ids"`
}

type CreateVirtualKeyRequest struct {
	VirtualKeyName  string                     `json:"name"`
	ProviderConfigs []VirtualKeyProviderAccess `json:"provider_configs"`
	CustomerID      *string                    `json:"customer_id,omitempty"`
}

type VirtualKeyProviderConfig struct {
	ProviderName  string   `json:"provider"`
	AllowedModels []string `json:"allowed_models"`
}

type VirtualKey struct {
	ID              string                     `json:"id"`
	VirtualKeyName  string                     `json:"name"`
	Value           string                     `json:"value"`
	IsActive        bool                       `json:"is_active"`
	ProviderConfigs []VirtualKeyProviderConfig `json:"provider_configs"`
}

type virtualKeyResponse struct {
	VirtualKey VirtualKey `json:"virtual_key"`
}

type deleteVirtualKeyResponse struct {
	Message string `json:"message"`
}

func (c *Client) CreateVirtualKey(
	ctx context.Context,
	input CreateVirtualKeyRequest,
) (*VirtualKey, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost virtual key: %w", err)
	}

	var response virtualKeyResponse
	if err := c.requestJSON(ctx, http.MethodPost, virtualKeysPath, bytes.NewReader(body), &response); err != nil {
		return nil, err
	}

	return &response.VirtualKey, nil
}

func (c *Client) GetVirtualKey(
	ctx context.Context,
	virtualKeyID string,
) (*VirtualKey, error) {
	path := virtualKeysPath + "/" + url.PathEscape(virtualKeyID)

	var response virtualKeyResponse
	if err := c.requestJSON(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}

	return &response.VirtualKey, nil
}

func (c *Client) DeleteVirtualKey(
	ctx context.Context,
	virtualKeyID string,
) error {
	path := virtualKeysPath + "/" + url.PathEscape(virtualKeyID)

	var response deleteVirtualKeyResponse
	return c.requestJSON(ctx, http.MethodDelete, path, nil, &response)
}
