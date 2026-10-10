package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createModelProvidersTable() *gormigrate.Migration {
	type ModelProvider struct {
		ID                 string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID              *string   `gorm:"type:uuid"`
		Name               string    `gorm:"not null"`
		APIFormat          string    `gorm:"not null"`
		BaseURL            string    `gorm:"not null"`
		CredentialSecretID string    `gorm:"type:uuid;not null"`
		CreatedAt          time.Time `gorm:"not null;default:now()"`
		UpdatedAt          time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610100004_create_model_providers",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ModelProvider{}); err != nil {
				return fmt.Errorf("create model providers table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE model_providers
				ADD CONSTRAINT model_providers_org_fk FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT model_providers_secret_fk FOREIGN KEY (credential_secret_id) REFERENCES secrets(id)
			`).Error; err != nil {
				return fmt.Errorf("add model provider references: %w", err)
			}
			return nil
		},
	}
}
