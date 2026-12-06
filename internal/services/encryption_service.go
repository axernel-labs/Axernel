package services

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
)

type EncryptionService interface {
	Encrypt(plaintext, bindingContext []byte) ([]byte, error)
	Decrypt(encryptedBytes, bindingContext []byte) ([]byte, error)
}

type EncryptionServiceSpec struct {
	EncryptionKey string
}

type encryptionService struct {
	cipher cipher.AEAD
}

func NewEncryptionService(spec EncryptionServiceSpec) (EncryptionService, error) {
	key, err := hex.DecodeString(spec.EncryptionKey)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("encryption key must contain 64 hexadecimal characters")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create encryption cipher: %w", err)
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("create authenticated encryption: %w", err)
	}

	return &encryptionService{cipher: aead}, nil
}

func (s *encryptionService) Encrypt(plaintext, bindingContext []byte) ([]byte, error) {
	return s.cipher.Seal(nil, nil, plaintext, bindingContext), nil
}

func (s *encryptionService) Decrypt(encryptedBytes, bindingContext []byte) ([]byte, error) {
	plaintext, err := s.cipher.Open(nil, nil, encryptedBytes, bindingContext)
	if err != nil {
		return nil, fmt.Errorf("decrypt data: %w", err)
	}
	return plaintext, nil
}
