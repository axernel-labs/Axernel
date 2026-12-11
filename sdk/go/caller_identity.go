package axernel

import "context"

// CallerIdentity is who the API token acts for.
type CallerIdentity struct {
	UserID           string
	UserName         string
	UserEmail        string
	OrganisationID   string
	OrganisationName string
}

// CallerIdentity works with any valid token, whatever its permissions.
func (c *Client) CallerIdentity(ctx context.Context) (*CallerIdentity, error) {
	user, response, err := c.API.UsersApi.GetCurrentUser(ctx).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	membership, err := tokenOrganisation(ctx, c.API)
	if err != nil {
		return nil, err
	}
	return &CallerIdentity{
		UserID:           user.Id,
		UserName:         user.Name,
		UserEmail:        user.Email,
		OrganisationID:   membership.Organisation.Id,
		OrganisationName: membership.Organisation.Name,
	}, nil
}
