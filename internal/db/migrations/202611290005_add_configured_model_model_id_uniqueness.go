package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addConfiguredModelModelIDUniqueness() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611290005_add_configured_model_model_id_uniqueness",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE UNIQUE INDEX configured_models_provider_model_id_unique
				ON configured_models (provider_id, model_id)
				WHERE deletion_timestamp IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add configured model upstream model uniqueness: %w", err)
			}
			return nil
		},
	}
}
