package axernel

import (
	"context"
	"iter"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type ComputeProvider struct {
	ID   string
	Name string
	// Type is docker or modal.
	Type string
}

type ComputeProviders struct {
	organisation *Organisation
}

// List returns the compute providers the organisation added. It does not include the server's built-in one.
func (c *ComputeProviders) List(ctx context.Context) iter.Seq2[*ComputeProvider, error] {
	return listInOrganisation(
		ctx, c.organisation, c.organisation.api.ComputeProvidersApi.ListComputeProviders, newComputeProvider,
	)
}

func (c *ComputeProviders) Find(ctx context.Context, name string) (*ComputeProvider, error) {
	return findByName(c.List(ctx), "compute provider", name, func(provider *ComputeProvider) (string, string) {
		return provider.ID, provider.Name
	})
}

func newComputeProvider(provider *api.ComputeProvider) *ComputeProvider {
	return &ComputeProvider{ID: provider.Id, Name: provider.Name, Type: string(provider.Type)}
}
