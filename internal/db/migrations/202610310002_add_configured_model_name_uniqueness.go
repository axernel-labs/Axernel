package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addConfiguredModelNameUniqueness() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610310002_add_configured_model_name_uniqueness",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE UNIQUE INDEX configured_models_provider_name_unique
				ON configured_models (provider_id, name)
			`).Error; err != nil {
				return fmt.Errorf("add configured model name uniqueness: %w", err)
			}

			return nil
		},
	}
}
