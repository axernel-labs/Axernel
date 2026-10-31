package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeLifecycle() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611010001_add_compute_lifecycle",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE compute_providers
				ADD COLUMN max_lifetime_minutes INTEGER,
				ADD COLUMN idle_timeout_minutes INTEGER
			`).Error; err != nil {
				return fmt.Errorf("add compute provider lifecycle settings: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN compute_idle_timeout_minutes INTEGER
			`).Error; err != nil {
				return fmt.Errorf("add session idle timeout: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE compute_instances
				ADD COLUMN max_lifetime_minutes INTEGER,
				ADD COLUMN idle_timeout_minutes INTEGER,
				ADD COLUMN active_run_id UUID,
				ADD CONSTRAINT compute_instances_active_run_fk
					FOREIGN KEY (active_run_id) REFERENCES runs(id)
			`).Error; err != nil {
				return fmt.Errorf("add compute instance lifecycle fields: %w", err)
			}

			return nil
		},
	}
}
