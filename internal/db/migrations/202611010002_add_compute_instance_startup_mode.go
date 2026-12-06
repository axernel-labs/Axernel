package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeInstanceStartupMode() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611010002_add_compute_instance_startup_mode",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE compute_instances
				ADD COLUMN startup_mode TEXT NOT NULL
			`).Error; err != nil {
				return fmt.Errorf("add compute instance startup mode: %w", err)
			}
			return nil
		},
	}
}
