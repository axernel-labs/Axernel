package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionMetadata() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611150001_add_session_metadata",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN metadata JSONB NOT NULL DEFAULT '{}'::jsonb
			`).Error; err != nil {
				return fmt.Errorf("add session metadata: %w", err)
			}
			return nil
		},
	}
}
