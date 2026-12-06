package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const accessTokenLifetime = time.Hour

var ErrAccessTokenExpired = errors.New("access token expired")

type AccessTokenService struct {
	secret []byte
}

func NewAccessTokenService(secret []byte) AccessTokenService {
	return AccessTokenService{secret: secret}
}

func (t AccessTokenService) Issue(userID string, now time.Time) (string, time.Time, error) {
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

func (t AccessTokenService) Verify(token string) (string, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return "", ErrAccessTokenExpired
	case err != nil:
		return "", fmt.Errorf("verify access token: %w", err)
	case claims.Subject == "":
		return "", errors.New("access token has no subject")
	}
	return claims.Subject, nil
}
