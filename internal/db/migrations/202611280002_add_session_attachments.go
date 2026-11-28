package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionAttachments() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611280002_add_session_attachments",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN attachments JSONB NOT NULL DEFAULT '[]'::jsonb
			`).Error; err != nil {
				return fmt.Errorf("add session attachments: %w", err)
			}
			return nil
		},
	}
}
