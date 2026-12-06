package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionCheckpointEnabled() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610280002_add_session_checkpoint_enabled",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN checkpoint_enabled BOOLEAN NOT NULL DEFAULT true
			`).Error; err != nil {
				return fmt.Errorf("add session checkpoint enabled flag: %w", err)
			}
			return nil
		},
	}
}
