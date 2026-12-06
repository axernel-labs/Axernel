package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addConfiguredModelRetirement() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611260002_add_configured_model_retirement",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE configured_models
				ADD COLUMN deletion_timestamp TIMESTAMPTZ
			`).Error; err != nil {
				return fmt.Errorf("add configured model deletion timestamp: %w", err)
			}

			if err := tx.Exec(`
				DROP INDEX configured_models_provider_name_unique;
				CREATE UNIQUE INDEX configured_models_provider_name_unique
				ON configured_models (provider_id, name)
				WHERE deletion_timestamp IS NULL
			`).Error; err != nil {
				return fmt.Errorf("exclude retired configured models from name uniqueness: %w", err)
			}

			return nil
		},
	}
}
