package axernel

import (
	"context"
	"io"
	"net/http"

	api "github.com/axernel-labs/axernel/apis/backend"
)

// newRequest is for uploads, downloads and streams, which the generated client reads fully into memory.
func newRequest(
	ctx context.Context, client *api.APIClient, method, path string, body io.Reader,
) (*http.Request, error) {
	configuration := client.GetConfig()
	request, err := http.NewRequestWithContext(ctx, method, configuration.Servers[0].URL+path, body)
	if err != nil {
		return nil, err
	}
	for name, value := range configuration.DefaultHeader {
		request.Header.Set(name, value)
	}
	return request, nil
}

func send(client *api.APIClient, request *http.Request) (*http.Response, error) {
	response, err := client.GetConfig().HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode >= http.StatusBadRequest {
		defer func() { _ = response.Body.Close() }()
		return nil, readError(response)
	}
	return response, nil
}

func download(ctx context.Context, client *api.APIClient, path string) (io.ReadCloser, error) {
	request, err := newRequest(ctx, client, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	response, err := send(client, request)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
