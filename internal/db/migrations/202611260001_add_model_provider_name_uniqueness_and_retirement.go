package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addModelProviderNameUniquenessAndRetirement() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611260001_add_model_provider_name_uniqueness_and_retirement",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE model_providers
				ADD COLUMN deletion_timestamp TIMESTAMPTZ,
				ADD COLUMN deleted_at TIMESTAMPTZ,
				ALTER COLUMN credential_secret_id DROP NOT NULL
			`).Error; err != nil {
				return fmt.Errorf("add model provider retirement: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX model_providers_organisation_name_unique
				ON model_providers (org_id, name)
				WHERE org_id IS NOT NULL AND deletion_timestamp IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add organisation model provider name uniqueness: %w", err)
			}

			return nil
		},
	}
}
