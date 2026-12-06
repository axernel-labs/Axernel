package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

type OrganisationSecretStoreSpec struct {
	SessionFactory db.SessionFactory
}

type organisationSecretStore struct {
	sessionFactory db.SessionFactory
}

func NewOrganisationSecretStore(spec OrganisationSecretStoreSpec) stores.OrganisationSecretStore {
	return &organisationSecretStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *organisationSecretStore) Create(ctx context.Context, secret *models.OrganisationSecret) error {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(secret).Error; err != nil {
		return translateDatabaseError("create organisation secret", err)
	}
	return nil
}

func (s *organisationSecretStore) Get(ctx context.Context, id string) (*models.OrganisationSecret, error) {
	database := s.sessionFactory.New(ctx)

	var secret models.OrganisationSecret
	err := database.Where("id = ?", id).First(&secret).Error
	if err != nil {
		return nil, translateDatabaseError("get organisation secret", err)
	}
	return &secret, nil
}

func (s *organisationSecretStore) UpdateData(
	ctx context.Context,
	secretID string,
	encryptedData []byte,
	keys models.SecretKeys,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.OrganisationSecret{}).
		Where("id = ?", secretID).
		Select("EncryptedData", "Keys").
		Updates(&models.OrganisationSecret{
			EncryptedData: encryptedData,
			Keys:          keys,
		})
	if result.Error != nil {
		return translateDatabaseError("update organisation secret data", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update organisation secret data", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *organisationSecretStore) Delete(
	ctx context.Context,
	secretID string,
) error {
	database := s.sessionFactory.New(ctx)

	err := database.
		Where("id = ?", secretID).
		Delete(&models.OrganisationSecret{}).
		Error
	if err != nil {
		return translateDatabaseError("delete organisation secret", err)
	}

	return nil
}
