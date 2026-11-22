package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

const (
	refreshCredentialBytes    = 32
	RefreshCredentialLifetime = 30 * 24 * time.Hour
)

func NewRefreshCredential() string {
	raw := make([]byte, refreshCredentialBytes)
	_, _ = rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func HashRefreshCredential(credential string) string {
	sum := sha256.Sum256([]byte(credential))
	return hex.EncodeToString(sum[:])
}
