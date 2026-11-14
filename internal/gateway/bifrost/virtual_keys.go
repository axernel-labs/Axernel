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

const (
	VirtualKeyHeader         = "x-bf-vk"
	virtualKeysPath          = "/api/governance/virtual-keys"
	virtualKeySearchPageSize = 100
)

type CreateVirtualKeyRequest struct {
	VirtualKeyName    string                      `json:"name"`
	AllowAllProviders bool                        `json:"allow_all_providers"`
	ProviderConfigs   []VirtualKeyProviderRequest `json:"provider_configs"`
	MCPConfigs        []VirtualKeyMCPRequest      `json:"mcp_configs,omitempty"`
	CustomerID        *string                     `json:"customer_id,omitempty"`
}

type CreateMCPVirtualKeyRequest struct {
	VirtualKeyName string                 `json:"name"`
	MCPConfigs     []VirtualKeyMCPRequest `json:"mcp_configs"`
}

type VirtualKeyProviderRequest struct {
	ProviderName   string   `json:"provider"`
	AllowedModels  []string `json:"allowed_models"`
	ProviderKeyIDs []string `json:"key_ids"`
}

type VirtualKeyMCPRequest struct {
	RegistrationName string   `json:"mcp_client_name"`
	AllowedTools     []string `json:"tools_to_execute"`
}

type VirtualKeyResponse struct {
	ID                string                       `json:"id"`
	VirtualKeyName    string                       `json:"name"`
	Value             string                       `json:"value"`
	IsActive          bool                         `json:"is_active"`
	CustomerID        *string                      `json:"customer_id,omitempty"`
	AllowAllProviders bool                         `json:"allow_all_providers"`
	ProviderConfigs   []VirtualKeyProviderResponse `json:"provider_configs"`
	MCPConfigs        []VirtualKeyMCPResponse      `json:"mcp_configs"`
}

type VirtualKeyProviderResponse struct {
	ProviderName  string                 `json:"provider"`
	AllowedModels []string               `json:"allowed_models"`
	AllowAllKeys  bool                   `json:"allow_all_keys"`
	Keys          []ProviderKeyReference `json:"keys"`
}

type ProviderKeyReference struct {
	KeyID string `json:"key_id"`
}

type VirtualKeyMCPResponse struct {
	Registration MCPRegistrationReference `json:"mcp_client"`
	AllowedTools []string                 `json:"tools_to_execute"`
}

type listVirtualKeysEnvelope struct {
	VirtualKeys []VirtualKeyResponse `json:"virtual_keys"`
	TotalCount  int                  `json:"total_count"`
}

type virtualKeyEnvelope struct {
	VirtualKey VirtualKeyResponse `json:"virtual_key"`
}

type deleteVirtualKeyResponse struct {
	Message string `json:"message"`
}

func (c *Client) CreateVirtualKey(
	ctx context.Context,
	input CreateVirtualKeyRequest,
) (*VirtualKeyResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost virtual key: %w", err)
	}

	var response virtualKeyEnvelope

	if err := c.requestJSON(
		ctx,
		http.MethodPost,
		virtualKeysPath,
		bytes.NewReader(body),
		&response,
	); err != nil {
		return nil, err
	}

	return &response.VirtualKey, nil
}

func (c *Client) CreateMCPVirtualKey(
	ctx context.Context,
	request CreateMCPVirtualKeyRequest,
) (*VirtualKeyResponse, error) {
	return c.CreateVirtualKey(ctx, CreateVirtualKeyRequest{
		VirtualKeyName:    request.VirtualKeyName,
		AllowAllProviders: false,
		ProviderConfigs:   []VirtualKeyProviderRequest{},
		MCPConfigs:        request.MCPConfigs,
	})
}

func (c *Client) GetVirtualKey(
	ctx context.Context,
	virtualKeyID string,
) (*VirtualKeyResponse, error) {
	path := virtualKeysPath + "/" + url.PathEscape(virtualKeyID)

	var response virtualKeyEnvelope

	if err := c.requestJSON(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	return &response.VirtualKey, nil
}

func (c *Client) FindVirtualKeyByName(
	ctx context.Context,
	name string,
) (*VirtualKeyResponse, bool, error) {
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

func (c *Client) DeleteVirtualKey(
	ctx context.Context,
	virtualKeyID string,
) error {
	path := virtualKeysPath + "/" + url.PathEscape(virtualKeyID)

	var response deleteVirtualKeyResponse

	return c.requestJSON(
		ctx,
		http.MethodDelete,
		path,
		nil,
		&response,
	)
}

func (c *Client) searchVirtualKeys(
	ctx context.Context,
	name string,
	offset int,
) (listVirtualKeysEnvelope, error) {
	query := url.Values{}
	query.Set("search", name)
	query.Set("limit", strconv.Itoa(virtualKeySearchPageSize))
	query.Set("offset", strconv.Itoa(offset))
	query.Set("sort_by", "id")
	query.Set("order", "asc")

	path := virtualKeysPath + "?" + query.Encode()

	var response listVirtualKeysEnvelope
	err := c.requestJSON(ctx, http.MethodGet, path, nil, &response)
	return response, err
}
