package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeProviderDefault() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610270001_add_compute_provider_default",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE compute_providers
				ADD COLUMN is_default BOOLEAN NOT NULL DEFAULT false
			`).Error; err != nil {
				return fmt.Errorf("add compute provider default flag: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX compute_providers_platform_default_unique
				ON compute_providers (is_default)
				WHERE org_id IS NULL AND is_default = true
			`).Error; err != nil {
				return fmt.Errorf("add platform compute provider default uniqueness: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX compute_providers_org_default_unique
				ON compute_providers (org_id)
				WHERE org_id IS NOT NULL AND is_default = true
			`).Error; err != nil {
				return fmt.Errorf("add organisation compute provider default uniqueness: %w", err)
			}
			return nil
		},
	}
}
