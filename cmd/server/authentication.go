package server

import (
	"net/http"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

func withoutAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := auth.WithIdentity(r.Context(), auth.Identity{
			AuthMethod: auth.AuthMethodSystem,
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
