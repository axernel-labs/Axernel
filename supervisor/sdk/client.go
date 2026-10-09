package sdk

import (
	"net/http"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
)

type ClientSpec struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// Client exposes generated endpoints through API and adds typed live streams.
type Client struct {
	API *api.APIClient
}

func NewClient(spec ClientSpec) *Client {
	configuration := api.NewConfiguration()
	configuration.Servers = api.ServerConfigurations{{URL: strings.TrimRight(spec.BaseURL, "/")}}
	configuration.HTTPClient = spec.HTTPClient
	if configuration.HTTPClient == nil {
		configuration.HTTPClient = http.DefaultClient
	}
	configuration.AddDefaultHeader("Authorization", "Bearer "+spec.Token)
	return &Client{API: api.NewAPIClient(configuration)}
}
