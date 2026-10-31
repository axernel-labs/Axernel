package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addPlatformModelProviderNameUniqueness() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610310001_add_platform_model_provider_name_uniqueness",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE UNIQUE INDEX model_providers_platform_name_unique
				ON model_providers (name)
				WHERE org_id IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add platform model provider name uniqueness: %w", err)
			}

			return nil
		},
	}
}
