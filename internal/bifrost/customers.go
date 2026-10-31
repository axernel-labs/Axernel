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

type BudgetConfiguration struct {
	ID            string  `json:"id,omitempty"`
	MaxLimitUSD   float64 `json:"max_limit"`
	ResetDuration string  `json:"reset_duration"`
}

type Budget struct {
	ID              string  `json:"id"`
	MaxLimitUSD     float64 `json:"max_limit"`
	ResetDuration   string  `json:"reset_duration"`
	CurrentUsageUSD float64 `json:"current_usage"`
}

type CreateCustomerRequest struct {
	CustomerName string                `json:"name"`
	Budgets      []BudgetConfiguration `json:"budgets,omitempty"`
}

type UpdateCustomerRequest struct {
	CustomerName *string                `json:"name,omitempty"`
	Budgets      *[]BudgetConfiguration `json:"budgets,omitempty"`
}

type Customer struct {
	ID           string   `json:"id"`
	CustomerName string   `json:"name"`
	Budgets      []Budget `json:"budgets"`
}

type customerResponse struct {
	Customer Customer `json:"customer"`
}

type customerSearchResponse struct {
	Customers  []Customer `json:"customers"`
	TotalCount int        `json:"total_count"`
}

func (c *Client) FindCustomerByName(
	ctx context.Context,
	customerName string,
) (*Customer, error) {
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

func (c *Client) searchCustomers(
	ctx context.Context,
	customerName string,
	offset int,
) (*customerSearchResponse, error) {
	query := url.Values{
		"search": {customerName},
		"limit":  {strconv.Itoa(customerSearchPageSize)},
		"offset": {strconv.Itoa(offset)},
	}

	path := customersPath + "?" + query.Encode()

	var response customerSearchResponse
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

func (c *Client) CreateCustomer(
	ctx context.Context,
	input CreateCustomerRequest,
) (*Customer, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost customer: %w", err)
	}

	var response customerResponse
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
) (*Customer, error) {
	path := customersPath + "/" + url.PathEscape(customerID)

	var response customerResponse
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
) (*Customer, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode Bifrost customer update: %w", err)
	}

	path := customersPath + "/" + url.PathEscape(customerID)

	var response customerResponse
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
