package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/handlers"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

func withoutAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := auth.WithIdentity(r.Context(), auth.Identity{
			AuthMethod: auth.AuthMethodSystem,
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type accessTokenAuthenticator struct {
	accessTokens auth.AccessTokenService
	logger       logger.Logger
}

func newJWTAuthnHandler(next http.Handler, authenticator accessTokenAuthenticator) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerCredential(r)
		if token == "" {
			handlers.WriteError(r.Context(), w, authenticator.logger,
				apperrors.Unauthenticated("Authorization header missing or invalid."))
			return
		}
		authenticator.serveAuthenticated(w, r, next, token)
	})
}

func newJWTCookieAuthnHandler(next http.Handler, authenticator accessTokenAuthenticator) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, _ := r.Cookie(handlers.AccessTokenCookieName)
		authenticator.serveAuthenticated(w, r, next, cookie.Value)
	})
}

func canAuthenticateWithCookie(r *http.Request) bool {
	cookie, err := r.Cookie(handlers.AccessTokenCookieName)
	return err == nil && cookie.Value != ""
}

func (a accessTokenAuthenticator) serveAuthenticated(w http.ResponseWriter, r *http.Request, next http.Handler, token string) {
	ctx := r.Context()
	userID, err := a.accessTokens.Verify(token)
	switch {
	case errors.Is(err, auth.ErrAccessTokenExpired):
		handlers.WriteError(ctx, w, a.logger, apperrors.Unauthenticated("Access token expired."))
		return
	case err != nil:
		handlers.WriteError(ctx, w, a.logger, apperrors.Unauthenticated("Invalid access token."))
		return
	}

	ctx = auth.WithIdentity(ctx, auth.Identity{
		Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: userID},
		AuthMethod: auth.AuthMethodSession,
	})
	next.ServeHTTP(w, r.WithContext(ctx))
}

type apiTokenAuthenticator struct {
	apiTokens auth.APITokenAuthenticator
	logger    logger.Logger
}

func newAPITokenAuthnHandler(next http.Handler, authenticator apiTokenAuthenticator) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		identity, err := authenticator.apiTokens.Authenticate(ctx, bearerCredential(r))
		if err != nil {
			handlers.WriteError(ctx, w, authenticator.logger, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithIdentity(ctx, identity)))
	})
}

func canAuthenticateWithAPIToken(r *http.Request) bool {
	return auth.IsAPITokenSecret(bearerCredential(r))
}

func bearerCredential(r *http.Request) string {
	credential, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found {
		return ""
	}
	return credential
}
