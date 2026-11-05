package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeInstanceCheckpointRestore() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611050001_add_compute_instance_checkpoint_restore",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE compute_instances
				ADD COLUMN checkpoint_run_id UUID,
				ADD CONSTRAINT compute_instances_checkpoint_run_fk
					FOREIGN KEY (checkpoint_run_id) REFERENCES runs(id)
			`).Error; err != nil {
				return fmt.Errorf("add compute instance checkpoint restore: %w", err)
			}
			return nil
		},
	}
}
