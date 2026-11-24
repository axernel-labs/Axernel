package auth

import (
	"context"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type AuthMethod string

const (
	AuthMethodSession  AuthMethod = "session"
	AuthMethodAPIToken AuthMethod = "api_token"
	AuthMethodSystem   AuthMethod = "system"
)

type PrincipalKind string

const PrincipalKindUser PrincipalKind = "user"

type Principal struct {
	Kind PrincipalKind
	ID   string
}

type Identity struct {
	Principal  Principal
	AuthMethod AuthMethod
	Token      *TokenIdentity
}

type identityContextKey struct{}

func WithIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, identityContextKey{}, identity)
}

func IdentityFromContext(ctx context.Context) (Identity, bool) {
	identity, found := ctx.Value(identityContextKey{}).(Identity)
	return identity, found
}

func RequireIdentity(ctx context.Context) (Identity, error) {
	identity, found := IdentityFromContext(ctx)
	if !found {
		return Identity{}, apperrors.Unauthenticated("Authentication is required.")
	}

	switch identity.AuthMethod {
	case AuthMethodSystem:
		return identity, nil
	case AuthMethodSession:
		if identity.Principal.isValid() {
			return identity, nil
		}
	case AuthMethodAPIToken:
		if identity.Principal.isValid() && identity.Token.isValid() {
			return identity, nil
		}
	}
	return Identity{}, apperrors.Unauthenticated("Invalid identity.")
}

func RequireUser(ctx context.Context) (Identity, error) {
	identity, err := RequireIdentity(ctx)
	if err != nil {
		return Identity{}, err
	}
	if identity.Principal.Kind != PrincipalKindUser {
		return Identity{}, apperrors.Forbidden("Requires a signed-in user.")
	}
	return identity, nil
}

func RequireSession(ctx context.Context) (Identity, error) {
	identity, err := RequireUser(ctx)
	if err != nil {
		return Identity{}, err
	}
	if identity.AuthMethod != AuthMethodSession {
		return Identity{}, apperrors.Forbidden("This action requires a browser session.")
	}
	return identity, nil
}

func (identity Identity) OrganisationID() string {
	if identity.Token == nil {
		return ""
	}
	return identity.Token.OrgID
}

func (principal Principal) isValid() bool {
	return principal.Kind == PrincipalKindUser && principal.ID != ""
}
