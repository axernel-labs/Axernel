package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addModelProviderStatus() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610300001_add_model_provider_status",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE model_providers
				ADD COLUMN generation BIGINT NOT NULL DEFAULT 1,
				ADD COLUMN status JSONB NOT NULL DEFAULT '{}'::jsonb
			`).Error; err != nil {
				return fmt.Errorf("add model provider status: %w", err)
			}
			return nil
		},
	}
}
