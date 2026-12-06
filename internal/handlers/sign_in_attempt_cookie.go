package handlers

import (
	"net/http"
	"time"
)

const (
	signInAttemptCookieName          = "axernel_sign_in_attempt"
	signInAttemptCookiePath          = "/api/v1/auth"
	signInAttemptCookieExtraLifetime = 5 * time.Minute
)

type signInAttemptCookie struct {
	secure bool
}

func (c signInAttemptCookie) set(w http.ResponseWriter, signedAttempt string, attemptExpiresAt time.Time) {
	expiresAt := attemptExpiresAt.Add(signInAttemptCookieExtraLifetime)
	http.SetCookie(w, &http.Cookie{
		Name:     signInAttemptCookieName,
		Value:    signedAttempt,
		Path:     signInAttemptCookiePath,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (c signInAttemptCookie) read(r *http.Request) string {
	cookie, err := r.Cookie(signInAttemptCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (c signInAttemptCookie) clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     signInAttemptCookieName,
		Value:    "",
		Path:     signInAttemptCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteLaxMode,
	})
}
