package auth

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	OAuthSignInAttemptSigningPurpose = "axernel-oauth-sign-in-attempt"
	signInAttemptLifetime            = 10 * time.Minute
	defaultReturnTo                  = "/"
)

var (
	ErrInvalidOAuthSignInAttempt = errors.New("invalid OAuth sign-in attempt")
	ErrOAuthSignInAttemptExpired = errors.New("OAuth sign-in attempt expired")
)

type OAuthProvider string

const OAuthProviderGitHub OAuthProvider = "github"

type OAuthSignInAttempt struct {
	Provider     OAuthProvider `json:"provider"`
	State        string        `json:"state"`
	CodeVerifier string        `json:"code_verifier"`
	ReturnTo     string        `json:"return_to"`
	ExpiresAt    time.Time     `json:"expires_at"`
}

func NewOAuthSignInAttempt(provider OAuthProvider, returnTo string, now time.Time) OAuthSignInAttempt {
	return OAuthSignInAttempt{
		Provider:     provider,
		State:        rand.Text(),
		CodeVerifier: oauth2.GenerateVerifier(),
		ReturnTo:     safeReturnTo(returnTo),
		ExpiresAt:    now.Add(signInAttemptLifetime),
	}
}

func (a OAuthSignInAttempt) Matches(provider OAuthProvider, state string) bool {
	return a.Provider == provider && a.State == state
}

func (a OAuthSignInAttempt) Sign(signer HMACSigner) (string, error) {
	payload, err := json.Marshal(a)
	if err != nil {
		return "", fmt.Errorf("encode OAuth sign-in attempt: %w", err)
	}
	return signer.Sign(payload), nil
}

func VerifyOAuthSignInAttempt(signer HMACSigner, signed string, now time.Time) (OAuthSignInAttempt, error) {
	payload, err := signer.Verify(signed)
	if err != nil {
		return OAuthSignInAttempt{}, ErrInvalidOAuthSignInAttempt
	}
	var attempt OAuthSignInAttempt
	if err := json.Unmarshal(payload, &attempt); err != nil {
		return OAuthSignInAttempt{}, ErrInvalidOAuthSignInAttempt
	}
	if !now.Before(attempt.ExpiresAt) {
		return OAuthSignInAttempt{}, ErrOAuthSignInAttemptExpired
	}
	return attempt, nil
}

func safeReturnTo(returnTo string) string {
	if !strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//") || strings.Contains(returnTo, `\`) {
		return defaultReturnTo
	}
	parsed, err := url.Parse(returnTo)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" {
		return defaultReturnTo
	}
	return returnTo
}
