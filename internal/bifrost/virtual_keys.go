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

const virtualKeysPath = "/api/governance/virtual-keys"

const virtualKeySearchPageSize = 100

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

type VirtualKeyProviderKey struct {
	KeyID string `json:"key_id"`
}

type VirtualKeyProviderConfig struct {
	ProviderName  string                  `json:"provider"`
	AllowedModels []string                `json:"allowed_models"`
	AllowAllKeys  bool                    `json:"allow_all_keys"`
	Keys          []VirtualKeyProviderKey `json:"keys"`
}

type VirtualKey struct {
	ID                string                     `json:"id"`
	VirtualKeyName    string                     `json:"name"`
	Value             string                     `json:"value"`
	IsActive          bool                       `json:"is_active"`
	CustomerID        *string                    `json:"customer_id,omitempty"`
	AllowAllProviders bool                       `json:"allow_all_providers"`
	ProviderConfigs   []VirtualKeyProviderConfig `json:"provider_configs"`
}

type listVirtualKeysResponse struct {
	VirtualKeys []VirtualKey `json:"virtual_keys"`
	TotalCount  int          `json:"total_count"`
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

func (c *Client) FindVirtualKeyByName(
	ctx context.Context,
	name string,
) (*VirtualKey, bool, error) {
	offset := 0

	for {
		page, err := c.searchVirtualKeys(ctx, name, offset)
		if err != nil {
			return nil, false, err
		}

		for _, key := range page.VirtualKeys {
			if key.VirtualKeyName == name {
				return &key, true, nil
			}
		}

		offset += len(page.VirtualKeys)
		if len(page.VirtualKeys) == 0 || offset >= page.TotalCount {
			return nil, false, nil
		}
	}
}

func (c *Client) searchVirtualKeys(
	ctx context.Context,
	name string,
	offset int,
) (listVirtualKeysResponse, error) {
	query := url.Values{}
	query.Set("search", name)
	query.Set("limit", strconv.Itoa(virtualKeySearchPageSize))
	query.Set("offset", strconv.Itoa(offset))
	query.Set("sort_by", "id")
	query.Set("order", "asc")

	path := virtualKeysPath + "?" + query.Encode()

	var response listVirtualKeysResponse
	err := c.requestJSON(ctx, http.MethodGet, path, nil, &response)
	return response, err
}

func (c *Client) DeleteVirtualKey(
	ctx context.Context,
	virtualKeyID string,
) error {
	path := virtualKeysPath + "/" + url.PathEscape(virtualKeyID)

	var response deleteVirtualKeyResponse
	return c.requestJSON(ctx, http.MethodDelete, path, nil, &response)
}
