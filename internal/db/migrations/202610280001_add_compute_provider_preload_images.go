package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeProviderPreloadImages() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610280001_add_compute_provider_preload_images",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
    ALTER TABLE compute_providers
    ADD COLUMN preload_images BOOLEAN NOT NULL DEFAULT false
   `).Error; err != nil {
				return fmt.Errorf("add compute provider preload images flag: %w", err)
			}
			return nil
		},
	}
}
