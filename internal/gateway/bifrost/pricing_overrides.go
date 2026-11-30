package bifrost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const pricingOverridesPath = "/api/governance/pricing-overrides"

type PricingScope string

const PricingScopeProvider PricingScope = "provider"

type PricingMatch string

const PricingMatchExact PricingMatch = "exact"

type RequestType string

const (
	RequestTypeChatCompletion RequestType = "chat_completion"
	RequestTypeResponses      RequestType = "responses"
)

type PricingOverrideRequest struct {
	Name         string        `json:"name"`
	ScopeKind    PricingScope  `json:"scope_kind"`
	ProviderName string        `json:"provider_id"`
	MatchType    PricingMatch  `json:"match_type"`
	Pattern      string        `json:"pattern"`
	RequestTypes []RequestType `json:"request_types"`
	Patch        PricingPatch  `json:"patch"`
}

type PricingPatch struct {
	InputCostPerToken           float64  `json:"input_cost_per_token"`
	OutputCostPerToken          float64  `json:"output_cost_per_token"`
	CacheReadInputTokenCost     *float64 `json:"cache_read_input_token_cost,omitempty"`
	CacheCreationInputTokenCost *float64 `json:"cache_creation_input_token_cost,omitempty"`
}

type PricingOverrideResponse struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	ScopeKind    PricingScope  `json:"scope_kind"`
	ProviderName *string       `json:"provider_id,omitempty"`
	MatchType    PricingMatch  `json:"match_type"`
	Pattern      string        `json:"pattern"`
	RequestTypes []RequestType `json:"request_types,omitempty"`
	PatchJSON    string        `json:"pricing_patch,omitempty"`
}

func (o PricingOverrideResponse) Patch() (PricingPatch, error) {
	var patch PricingPatch
	if err := json.Unmarshal([]byte(o.PatchJSON), &patch); err != nil {
		return PricingPatch{}, fmt.Errorf("decode Bifrost pricing override %s patch: %w", o.ID, err)
	}
	return patch, nil
}

type listPricingOverridesEnvelope struct {
	PricingOverrides []PricingOverrideResponse `json:"pricing_overrides"`
}

type pricingOverrideEnvelope struct {
	PricingOverride PricingOverrideResponse `json:"pricing_override"`
}

func (c *Client) ListPricingOverrides(ctx context.Context, providerName string) ([]PricingOverrideResponse, error) {
	path := pricingOverridesPath + "?provider_id=" + url.QueryEscape(providerName)

	var response listPricingOverridesEnvelope
	if err := c.requestJSON(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}
	return response.PricingOverrides, nil
}

func (c *Client) CreatePricingOverride(
	ctx context.Context,
	input PricingOverrideRequest,
) (*PricingOverrideResponse, error) {
	return c.writePricingOverride(ctx, http.MethodPost, pricingOverridesPath, input)
}

func (c *Client) UpdatePricingOverride(
	ctx context.Context,
	overrideID string,
	input PricingOverrideRequest,
) (*PricingOverrideResponse, error) {
	return c.writePricingOverride(ctx, http.MethodPut, pricingOverridePath(overrideID), input)
}

func (c *Client) DeletePricingOverride(ctx context.Context, overrideID string) error {
	var response struct{}
	return c.requestJSON(ctx, http.MethodDelete, pricingOverridePath(overrideID), nil, &response)
}

func (c *Client) writePricingOverride(
	ctx context.Context,
	method string,
	path string,
	input PricingOverrideRequest,
) (*PricingOverrideResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost pricing override: %w", err)
	}

	var response pricingOverrideEnvelope
	if err := c.requestJSON(ctx, method, path, bytes.NewReader(body), &response); err != nil {
		return nil, err
	}
	return &response.PricingOverride, nil
}

func pricingOverridePath(overrideID string) string {
	return pricingOverridesPath + "/" + url.PathEscape(overrideID)
}
