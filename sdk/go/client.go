package axernel

import (
	"errors"
	"net/http"
	"os"
	"strings"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type ClientSpec struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	// MaxRetries applies to requests that are safe to repeat. Zero means 2; a negative value turns retries off.
	MaxRetries int
}

type Client struct {
	// API is the generated client, for calls this package does not cover.
	API *api.APIClient

	Organisation *Organisation
	Projects     *Projects
}

func NewClient(spec ClientSpec) *Client {
	configuration := api.NewConfiguration()
	configuration.Servers = api.ServerConfigurations{{URL: strings.TrimRight(spec.BaseURL, "/")}}
	configuration.HTTPClient = retryingHTTPClient(spec)
	if spec.Token != "" {
		configuration.AddDefaultHeader("Authorization", "Bearer "+spec.Token)
	}
	generated := api.NewAPIClient(configuration)
	organisation := newOrganisation(generated)
	return &Client{
		API:          generated,
		Organisation: organisation,
		Projects:     &Projects{organisation: organisation},
	}
}

// NewClientFromEnv reads AXERNEL_URL and AXERNEL_API_TOKEN.
func NewClientFromEnv() (*Client, error) {
	baseURL, token := os.Getenv("AXERNEL_URL"), os.Getenv("AXERNEL_API_TOKEN")
	if baseURL == "" || token == "" {
		return nil, errors.New("set AXERNEL_URL and AXERNEL_API_TOKEN")
	}
	return NewClient(ClientSpec{BaseURL: baseURL, Token: token}), nil
}

func retryingHTTPClient(spec ClientSpec) *http.Client {
	httpClient := http.Client{}
	if spec.HTTPClient != nil {
		httpClient = *spec.HTTPClient
	}
	if httpClient.Transport == nil {
		httpClient.Transport = http.DefaultTransport
	}

	maxRetries := spec.MaxRetries
	if maxRetries == 0 {
		maxRetries = defaultMaxRetries
	}
	if maxRetries > 0 {
		httpClient.Transport = &retryTransport{next: httpClient.Transport, maxRetries: maxRetries}
	}
	return &httpClient
}
