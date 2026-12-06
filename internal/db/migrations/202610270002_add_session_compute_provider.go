package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionComputeProvider() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610270002_add_session_compute_provider",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN compute_provider_id UUID NOT NULL,
				ADD CONSTRAINT sessions_compute_provider_fk
					FOREIGN KEY (compute_provider_id) REFERENCES compute_providers(id)
			`).Error; err != nil {
				return fmt.Errorf("add session compute provider: %w", err)
			}
			return nil
		},
	}
}
