package axernel

import (
	"context"
	"iter"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type Model struct {
	ID   string
	Name string
	// UpstreamID is what the model provider calls the model.
	UpstreamID string
	ProviderID string
	// BuiltIn means the model comes with this Axernel server, not from the organisation.
	BuiltIn bool
}

type ModelProvider struct {
	ID      string
	Name    string
	BaseURL string
	BuiltIn bool
}

type Models struct {
	organisation *Organisation
}

type ModelProviders struct {
	organisation *Organisation
}

// List returns every model the organisation's agents can use.
func (m *Models) List(ctx context.Context) iter.Seq2[*Model, error] {
	return listInOrganisation(ctx, m.organisation, m.organisation.api.ConfiguredModelsApi.ListConfiguredModels, newModel)
}

func (m *Models) Find(ctx context.Context, name string) (*Model, error) {
	return findByName(m.List(ctx), "model", name, func(model *Model) (string, string) {
		return model.ID, model.Name
	})
}

func (m *ModelProviders) List(ctx context.Context) iter.Seq2[*ModelProvider, error] {
	return listInOrganisation(ctx, m.organisation, m.organisation.api.ModelProvidersApi.ListModelProviders, newModelProvider)
}

func (m *ModelProviders) Find(ctx context.Context, name string) (*ModelProvider, error) {
	return findByName(m.List(ctx), "model provider", name, func(provider *ModelProvider) (string, string) {
		return provider.ID, provider.Name
	})
}

func newModel(model *api.ConfiguredModel) *Model {
	return &Model{
		ID:         model.Id,
		Name:       model.Name,
		UpstreamID: model.ModelId,
		ProviderID: model.ProviderId,
		BuiltIn:    model.Owner == api.CONFIGURED_MODEL_OWNER_PLATFORM,
	}
}

func newModelProvider(provider *api.ModelProvider) *ModelProvider {
	return &ModelProvider{
		ID:      provider.Id,
		Name:    provider.Name,
		BaseURL: provider.BaseUrl,
		BuiltIn: provider.Owner == api.MODEL_PROVIDER_OWNER_PLATFORM,
	}
}
