package services

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/google/uuid"
)

type SecretService interface {
	CreateInternal(ctx context.Context, orgID *string, name string, data models.SecretData) (*models.Secret, error)
	UpdateInternal(ctx context.Context, orgID *string, secretID string, data models.SecretData) error
	DeleteInternal(ctx context.Context, orgID *string, secretID string) error
	ResolveInternal(ctx context.Context, orgID *string, secretID string, key string) (string, error)
	ResolveInternalData(ctx context.Context, orgID *string, secretID string) (models.SecretData, error)
}

type SecretServiceSpec struct {
	SecretStore       stores.SecretStore
	EncryptionService EncryptionService
}

type secretService struct {
	secrets    stores.SecretStore
	encryption EncryptionService
}

func NewSecretService(spec SecretServiceSpec) SecretService {
	return &secretService{
		secrets:    spec.SecretStore,
		encryption: spec.EncryptionService,
	}
}

func (s *secretService) CreateInternal(
	ctx context.Context,
	orgID *string,
	name string,
	data models.SecretData,
) (*models.Secret, error) {
	secret := &models.Secret{
		ID:       uuid.NewString(),
		OrgID:    orgID,
		Name:     name,
		Internal: true,
		Keys:     slices.Sorted(maps.Keys(data)),
	}

	plaintext, err := json.Marshal(data)
	if err != nil {
		return nil, apperrors.Internal(
			"Unable to create secret.",
			fmt.Errorf("encode secret data: %w", err),
		)
	}

	secret.EncryptedData, err = s.encryption.Encrypt(plaintext, []byte(secret.ID))
	if err != nil {
		return nil, apperrors.Internal(
			"Unable to create secret.",
			fmt.Errorf("encrypt secret data: %w", err),
		)
	}

	if err := s.secrets.Create(ctx, secret); err != nil {
		return nil, err
	}
	return secret, nil
}

func (s *secretService) UpdateInternal(
	ctx context.Context,
	orgID *string,
	secretID string,
	data models.SecretData,
) error {
	secret, err := s.secrets.Get(ctx, secretID)
	if err != nil {
		return err
	}
	if !secret.Internal || !sameSecretOwner(secret.OrgID, orgID) {
		return apperrors.NotFound("Resource not found.")
	}

	plaintext, err := json.Marshal(data)
	if err != nil {
		return apperrors.Internal(
			"Unable to update secret.",
			fmt.Errorf("encode secret data: %w", err),
		)
	}

	encryptedData, err := s.encryption.Encrypt(plaintext, []byte(secret.ID))
	if err != nil {
		return apperrors.Internal(
			"Unable to update secret.",
			fmt.Errorf("encrypt secret data: %w", err),
		)
	}

	return s.secrets.UpdateData(ctx, secret.ID, encryptedData, slices.Sorted(maps.Keys(data)))
}

func (s *secretService) DeleteInternal(
	ctx context.Context,
	orgID *string,
	secretID string,
) error {
	secret, err := s.secrets.Get(ctx, secretID)
	if apperrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if !secret.Internal || !sameSecretOwner(secret.OrgID, orgID) {
		return apperrors.NotFound("Resource not found.")
	}

	return s.secrets.Delete(ctx, secret.ID)
}

func (s *secretService) ResolveInternal(ctx context.Context, orgID *string, secretID string, key string) (string, error) {
	data, err := s.ResolveInternalData(ctx, orgID, secretID)
	if err != nil {
		return "", err
	}

	value, exists := data[key]
	if !exists {
		return "", apperrors.NotFound("The requested credential key was not found.")
	}
	return value, nil
}

func (s *secretService) ResolveInternalData(
	ctx context.Context,
	orgID *string,
	secretID string,
) (models.SecretData, error) {
	secret, err := s.secrets.Get(ctx, secretID)
	if err != nil {
		return nil, err
	}
	if !secret.Internal || !sameSecretOwner(secret.OrgID, orgID) {
		return nil, apperrors.NotFound("Resource not found.")
	}

	plaintext, err := s.encryption.Decrypt(secret.EncryptedData, []byte(secret.ID))
	if err != nil {
		return nil, apperrors.Internal(
			"Unable to resolve secret.",
			fmt.Errorf("decrypt secret data: %w", err),
		)
	}

	var data models.SecretData
	if err := json.Unmarshal(plaintext, &data); err != nil {
		return nil, apperrors.Internal(
			"Unable to resolve secret.",
			fmt.Errorf("decode secret data: %w", err),
		)
	}

	return data, nil
}

func sameSecretOwner(firstOrgID, secondOrgID *string) bool {
	if firstOrgID == nil || secondOrgID == nil {
		return firstOrgID == nil && secondOrgID == nil
	}
	return *firstOrgID == *secondOrgID
}
