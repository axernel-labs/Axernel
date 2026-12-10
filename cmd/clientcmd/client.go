package clientcmd

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	sdk "github.com/Stackdome/Axernel-Strands/sdk/go"
)

const apiRequestTimeout = 30 * time.Second

func clientForCommand() (*sdk.Client, error) {
	baseURL := strings.TrimSpace(os.Getenv("AXERNEL_URL"))
	token := strings.TrimSpace(os.Getenv("AXERNEL_API_TOKEN"))

	var saved credentials
	if baseURL == "" || token == "" {
		var err error
		saved, err = loadCredentials()
		if err != nil {
			return nil, err
		}
	}
	if baseURL == "" {
		baseURL = saved.Server
	}
	if baseURL == "" {
		return nil, errors.New("run axernel login --server URL or set AXERNEL_URL and AXERNEL_API_TOKEN")
	}
	server, err := parseServerURL(baseURL)
	if err != nil {
		return nil, err
	}
	if token == "" && server.String() == saved.Server {
		token = saved.Token
	}
	if token == "" {
		return nil, errors.New("run axernel login for this server or set AXERNEL_API_TOKEN")
	}

	return sdk.NewClient(sdk.ClientSpec{
		BaseURL:    server.String(),
		Token:      token,
		HTTPClient: &http.Client{Timeout: apiRequestTimeout},
	}), nil
}

func parseServerURL(raw string) (*url.URL, error) {
	server, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil || server.Hostname() == "" ||
		(server.Scheme != "http" && server.Scheme != "https") ||
		server.User != nil || server.ForceQuery || server.RawQuery != "" || server.Fragment != "" {
		return nil, errors.New("server must be an HTTP or HTTPS URL without credentials, a query, or a fragment")
	}
	return server, nil
}

func apiError(operation string, err error) error {
	var response *api.GenericOpenAPIError
	if errors.As(err, &response) {
		if failure, ok := response.Model().(api.APIError); ok {
			return fmt.Errorf("%s: %s: %w", operation, failure.Message, err)
		}
	}
	return fmt.Errorf("%s: %w", operation, err)
}
