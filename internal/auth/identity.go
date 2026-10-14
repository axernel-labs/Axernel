package auth

import "context"

type AuthMethod string

const (
	AuthMethodSession  AuthMethod = "session"
	AuthMethodAPIToken AuthMethod = "api_token"
	AuthMethodSystem   AuthMethod = "system"
)

type Identity struct {
	UserID     string
	AuthMethod AuthMethod
	Token      *TokenIdentity
}

type TokenIdentity struct {
	ID          string
	OrgID       string
	Permissions []TokenPermission
}

type TokenPermission struct {
	Resource    Resource
	Actions     []Action
	ResourceIDs []string
}

type identityContextKey struct{}

func WithIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, identityContextKey{}, identity)
}

func IdentityFromContext(ctx context.Context) (Identity, bool) {
	identity, found := ctx.Value(identityContextKey{}).(Identity)
	return identity, found
}
