package auth

import (
	"context"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type ActiveAPIToken struct {
	ID                 string
	OrgID              string
	OwnerUserID        string
	ProjectIDs         []string
	ProjectGrants      []Permission
	OrganisationGrants []Permission
}

type APITokenResolver interface {
	ActiveAPIToken(ctx context.Context, secretHash string, now time.Time) (*ActiveAPIToken, error)
}

type APITokenAuthenticator struct {
	tokens APITokenResolver
}

func NewAPITokenAuthenticator(tokens APITokenResolver) APITokenAuthenticator {
	return APITokenAuthenticator{tokens: tokens}
}

func (a APITokenAuthenticator) Authenticate(ctx context.Context, secret string) (Identity, error) {
	token, err := a.tokens.ActiveAPIToken(ctx, HashAPITokenSecret(secret), time.Now().UTC())
	if apperrors.IsNotFound(err) {
		return Identity{}, apperrors.Unauthenticated("Invalid API token.")
	}
	if err != nil {
		return Identity{}, err
	}
	return Identity{
		Principal:  Principal{Kind: PrincipalKindUser, ID: token.OwnerUserID},
		AuthMethod: AuthMethodAPIToken,
		Token: &TokenIdentity{
			ID:                 token.ID,
			OrgID:              token.OrgID,
			ProjectIDs:         token.ProjectIDs,
			ProjectGrants:      mapToTokenGrants(token.ProjectGrants),
			OrganisationGrants: mapToTokenGrants(token.OrganisationGrants),
		},
	}, nil
}

func mapToTokenGrants(permissions []Permission) []TokenGrant {
	grants := make([]TokenGrant, 0, len(permissions))
	for _, permission := range permissions {
		grants = append(grants, GrantAllIDs(permission))
	}
	return grants
}
