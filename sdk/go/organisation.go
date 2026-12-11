package axernel

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"sync"

	api "github.com/axernel-labs/axernel/apis/backend"
)

// Organisation is the one the API token belongs to.
type Organisation struct {
	Models           *Models
	ModelProviders   *ModelProviders
	ComputeProviders *ComputeProviders
	// Files are shared by every project in the organisation.
	Files *Files

	api     *api.APIClient
	idMutex sync.Mutex
	id      string
}

func newOrganisation(client *api.APIClient) *Organisation {
	organisation := &Organisation{api: client}
	organisation.Models = &Models{organisation: organisation}
	organisation.ModelProviders = &ModelProviders{organisation: organisation}
	organisation.ComputeProviders = &ComputeProviders{organisation: organisation}
	organisation.Files = &Files{api: client, path: organisation.filesPath}
	return organisation
}

// findID asks the server which organisation the token belongs to, and remembers the answer.
// Two callers may both ask at first; they get the same answer.
func (o *Organisation) findID(ctx context.Context) (string, error) {
	if id := o.knownID(); id != "" {
		return id, nil
	}
	membership, err := tokenOrganisation(ctx, o.api)
	if err != nil {
		return "", err
	}

	o.idMutex.Lock()
	defer o.idMutex.Unlock()
	o.id = membership.Organisation.Id
	return o.id, nil
}

func (o *Organisation) knownID() string {
	o.idMutex.Lock()
	defer o.idMutex.Unlock()
	return o.id
}

func (o *Organisation) filesPath(ctx context.Context) (string, error) {
	organisationID, err := o.findID(ctx)
	if err != nil {
		return "", err
	}
	return "/api/v1/organisations/" + url.PathEscape(organisationID) + "/files", nil
}

func tokenOrganisation(ctx context.Context, client *api.APIClient) (*api.CurrentUserOrganisation, error) {
	memberships, response, err := client.OrganisationsApi.ListCurrentUserOrganisations(ctx).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	if len(memberships.Items) != 1 {
		return nil, errors.New("the API token does not belong to an organisation")
	}
	return &memberships.Items[0], nil
}

func listInOrganisation[Item, Generated any, P pageResult[Generated], R pageRequest[R, P]](
	ctx context.Context,
	organisation *Organisation,
	newRequest func(ctx context.Context, organisationID string) R,
	convert func(*Generated) *Item,
) iter.Seq2[*Item, error] {
	return func(yield func(*Item, error) bool) {
		organisationID, err := organisation.findID(ctx)
		if err != nil {
			yield(nil, err)
			return
		}
		listAll(newRequest(ctx, organisationID), convert)(yield)
	}
}
