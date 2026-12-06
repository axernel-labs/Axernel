package compute

import (
	"context"
	"net/http"
)

type EndpointProvider interface {
	GetServiceEndpoint(ctx context.Context, reference InstanceReference, port int) (Endpoint, error)
}

type Endpoint struct {
	URL     string
	Headers http.Header
}
