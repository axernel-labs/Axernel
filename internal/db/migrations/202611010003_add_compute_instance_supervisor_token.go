package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addComputeInstanceSupervisorToken() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611010003_add_compute_instance_supervisor_token",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE compute_instances
				ADD COLUMN supervisor_token_secret_id UUID,
				ADD COLUMN supervisor_token_secret_key_name TEXT,
				ADD CONSTRAINT compute_instances_supervisor_token_secret_fk
					FOREIGN KEY (supervisor_token_secret_id) REFERENCES secrets(id)
			`).Error; err != nil {
				return fmt.Errorf("add compute instance supervisor token: %w", err)
			}
			return nil
		},
	}
}
