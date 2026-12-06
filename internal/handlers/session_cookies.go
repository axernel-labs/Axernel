package handlers

import (
	"net/http"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/services"
)

const (
	AccessTokenCookieName  = "axernel_access_token"
	RefreshTokenCookieName = "axernel_refresh_token"
	refreshTokenCookiePath = "/api/v1/auth"
)

type sessionCookies struct {
	secure bool
}

func (c sessionCookies) set(w http.ResponseWriter, signedIn *services.SignedInUser) {
	c.write(w, AccessTokenCookieName, signedIn.AccessToken, "/", signedIn.AccessTokenExpiresAt)
	c.write(w, RefreshTokenCookieName, signedIn.RefreshToken, refreshTokenCookiePath, signedIn.RefreshTokenExpiresAt)
}

func (c sessionCookies) clear(w http.ResponseWriter) {
	c.write(w, AccessTokenCookieName, "", "/", time.Time{})
	c.write(w, RefreshTokenCookieName, "", refreshTokenCookiePath, time.Time{})
}

func (c sessionCookies) write(w http.ResponseWriter, name, value, path string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if expiresAt.IsZero() {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Expires:  expiresAt,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteStrictMode,
	})
}
