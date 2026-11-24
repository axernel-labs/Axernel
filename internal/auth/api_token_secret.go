package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

const (
	APITokenSecretPrefix        = "axk_"
	apiTokenSecretBytes         = 32
	apiTokenDisplayPrefixLength = len(APITokenSecretPrefix) + 8
)

func NewAPITokenSecret() string {
	raw := make([]byte, apiTokenSecretBytes)
	_, _ = rand.Read(raw)
	return APITokenSecretPrefix + base64.RawURLEncoding.EncodeToString(raw)
}

func IsAPITokenSecret(credential string) bool {
	return strings.HasPrefix(credential, APITokenSecretPrefix)
}

func HashAPITokenSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func APITokenDisplayPrefix(secret string) string {
	return secret[:apiTokenDisplayPrefixLength]
}
