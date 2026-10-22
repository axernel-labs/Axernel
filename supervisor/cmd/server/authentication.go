package server

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

func newAuthenticationMiddleware(next http.Handler, token string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET "+submissionRoute, next)
	mux.Handle("POST "+submissionRoute, next)
	mux.Handle(submissionMCPRoute, next)
	mux.Handle("/", authenticate(next, token))
	return mux
}

func authenticate(next http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") ||
			subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
			writeJSON(
				w,
				http.StatusUnauthorized,
				map[string]string{"code": "unauthorized", "message": "Backend authentication is required"},
			)
			return
		}
		next.ServeHTTP(w, r)
	})
}
