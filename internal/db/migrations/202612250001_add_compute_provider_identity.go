package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeProviderIdentity() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612250001_add_compute_provider_identity",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`ALTER TABLE compute_providers ADD COLUMN provider_identity TEXT`).Error; err != nil {
				return fmt.Errorf("add compute provider identity: %w", err)
			}
			return nil
		},
	}
}
