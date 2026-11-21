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

func requireIdentity(ctx context.Context) (Identity, error) {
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

func (principal Principal) isValid() bool {
	return principal.Kind == PrincipalKindUser && principal.ID != ""
}
