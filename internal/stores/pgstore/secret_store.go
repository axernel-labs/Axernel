package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

type SecretStoreSpec struct {
	SessionFactory db.SessionFactory
}

type secretStore struct {
	sessionFactory db.SessionFactory
}

func NewSecretStore(spec SecretStoreSpec) stores.SecretStore {
	return &secretStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *secretStore) Create(ctx context.Context, secret *models.Secret) error {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(secret).Error; err != nil {
		return translateDatabaseError("create secret", err)
	}
	return nil
}

func (s *secretStore) Get(ctx context.Context, id string) (*models.Secret, error) {
	database := s.sessionFactory.New(ctx)

	var secret models.Secret
	err := database.Where("id = ?", id).First(&secret).Error
	if err != nil {
		return nil, translateDatabaseError("get secret", err)
	}
	return &secret, nil
}

func (s *secretStore) UpdateData(
	ctx context.Context,
	secretID string,
	encryptedData []byte,
	keys models.SecretKeys,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.Secret{}).
		Where("id = ?", secretID).
		Select("EncryptedData", "Keys").
		Updates(&models.Secret{
			EncryptedData: encryptedData,
			Keys:          keys,
		})
	if result.Error != nil {
		return translateDatabaseError("update secret data", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update secret data", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *secretStore) Delete(
	ctx context.Context,
	secretID string,
) error {
	database := s.sessionFactory.New(ctx)

	err := database.
		Where("id = ?", secretID).
		Delete(&models.Secret{}).
		Error
	if err != nil {
		return translateDatabaseError("delete secret", err)
	}

	return nil
}
