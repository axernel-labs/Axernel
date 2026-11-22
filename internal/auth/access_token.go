package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const accessTokenLifetime = time.Hour

type AccessTokenGenerator struct {
	secret []byte
}

func NewAccessTokenGenerator(secret []byte) AccessTokenGenerator {
	return AccessTokenGenerator{secret: secret}
}

func (t AccessTokenGenerator) Issue(userID string, now time.Time) (string, time.Time, error) {
	expiresAt := now.Add(accessTokenLifetime)
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return token, expiresAt, nil
}
