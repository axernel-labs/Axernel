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

const customersPath = "/api/governance/customers"

const customerSearchPageSize = 100

type CreateCustomerRequest struct {
	CustomerName string          `json:"name"`
	Budgets      []BudgetRequest `json:"budgets,omitempty"`
}

type UpdateCustomerRequest struct {
	CustomerName *string          `json:"name,omitempty"`
	Budgets      *[]BudgetRequest `json:"budgets,omitempty"`
}

type BudgetRequest struct {
	ID            string  `json:"id,omitempty"`
	MaxLimitUSD   float64 `json:"max_limit"`
	ResetDuration string  `json:"reset_duration"`
}

type CustomerResponse struct {
	ID           string           `json:"id"`
	CustomerName string           `json:"name"`
	Budgets      []BudgetResponse `json:"budgets"`
}

type BudgetResponse struct {
	ID              string  `json:"id"`
	MaxLimitUSD     float64 `json:"max_limit"`
	ResetDuration   string  `json:"reset_duration"`
	CurrentUsageUSD float64 `json:"current_usage"`
}

type customerEnvelope struct {
	Customer CustomerResponse `json:"customer"`
}

type customerSearchEnvelope struct {
	Customers  []CustomerResponse `json:"customers"`
	TotalCount int                `json:"total_count"`
}

func (c *Client) FindCustomerByName(
	ctx context.Context,
	customerName string,
) (*CustomerResponse, error) {
	offset := 0

	for {
		page, err := c.searchCustomers(ctx, customerName, offset)
		if err != nil {
			return nil, err
		}

		for _, customer := range page.Customers {
			if customer.CustomerName == customerName {
				return &customer, nil
			}
		}

		offset += len(page.Customers)
		if len(page.Customers) == 0 || offset >= page.TotalCount {
			return nil, nil
		}
	}
}

func (c *Client) CreateCustomer(
	ctx context.Context,
	input CreateCustomerRequest,
) (*CustomerResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost customer: %w", err)
	}

	var response customerEnvelope
	if err := c.requestJSON(
		ctx,
		http.MethodPost,
		customersPath,
		bytes.NewReader(body),
		&response,
	); err != nil {
		return nil, err
	}

	return &response.Customer, nil
}

func (c *Client) GetCustomer(
	ctx context.Context,
	customerID string,
) (*CustomerResponse, error) {
	path := customersPath + "/" + url.PathEscape(customerID)

	var response customerEnvelope
	if err := c.requestJSON(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	return &response.Customer, nil
}

func (c *Client) UpdateCustomer(
	ctx context.Context,
	customerID string,
	input UpdateCustomerRequest,
) (*CustomerResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost customer update: %w", err)
	}

	path := customersPath + "/" + url.PathEscape(customerID)

	var response customerEnvelope
	if err := c.requestJSON(
		ctx,
		http.MethodPut,
		path,
		bytes.NewReader(body),
		&response,
	); err != nil {
		return nil, err
	}

	return &response.Customer, nil
}

func (c *Client) searchCustomers(
	ctx context.Context,
	customerName string,
	offset int,
) (*customerSearchEnvelope, error) {
	query := url.Values{
		"search": {customerName},
		"limit":  {strconv.Itoa(customerSearchPageSize)},
		"offset": {strconv.Itoa(offset)},
	}

	path := customersPath + "?" + query.Encode()

	var response customerSearchEnvelope
	if err := c.requestJSON(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	return &response, nil
}
