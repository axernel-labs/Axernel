package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

var ErrInvalidSignature = errors.New("invalid signature")

type HMACSigner struct {
	key []byte
}

func NewHMACSigner(secret []byte, purpose string) HMACSigner {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(purpose))
	return HMACSigner{key: mac.Sum(nil)}
}

func (s HMACSigner) Sign(payload []byte) string {
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	return encodedPayload + "." + s.signature(encodedPayload)
}

func (s HMACSigner) Verify(signed string) ([]byte, error) {
	encodedPayload, signature, found := strings.Cut(signed, ".")
	if !found || !hmac.Equal([]byte(signature), []byte(s.signature(encodedPayload))) {
		return nil, ErrInvalidSignature
	}
	payload, err := base64.RawURLEncoding.DecodeString(encodedPayload)
	if err != nil {
		return nil, ErrInvalidSignature
	}
	return payload, nil
}

func (s HMACSigner) signature(encodedPayload string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(encodedPayload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
