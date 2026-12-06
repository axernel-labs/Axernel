package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createComputeProvidersTable() *gormigrate.Migration {
	type ComputeProvider struct {
		ID                 string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID              *string         `gorm:"type:uuid"`
		Name               string          `gorm:"not null"`
		Type               string          `gorm:"not null"`
		CredentialSecretID *string         `gorm:"type:uuid"`
		Configuration      json.RawMessage `gorm:"type:jsonb;not null"`
		DeletionTimestamp  *time.Time
		CreatedAt          time.Time `gorm:"not null;default:now()"`
		UpdatedAt          time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610260002_create_compute_providers",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ComputeProvider{}); err != nil {
				return fmt.Errorf("create compute providers table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE compute_providers
				ADD CONSTRAINT compute_providers_org_fk FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT compute_providers_credential_secret_fk
					FOREIGN KEY (credential_secret_id) REFERENCES secrets(id)
			`).Error; err != nil {
				return fmt.Errorf("add compute provider constraints: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX compute_providers_platform_name_unique
				ON compute_providers (name) WHERE org_id IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add platform compute provider name uniqueness: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX compute_providers_org_name_unique
				ON compute_providers (org_id, name) WHERE org_id IS NOT NULL
			`).Error; err != nil {
				return fmt.Errorf("add organisation compute provider name uniqueness: %w", err)
			}
			return nil
		},
	}
}
