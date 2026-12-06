package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func allowEnvironmentWithoutCurrentVersion() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610230001_allow_environment_without_current_version",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE environments ALTER COLUMN current_version_id DROP NOT NULL
			`).Error; err != nil {
				return fmt.Errorf("allow environment creation before its first version: %w", err)
			}
			return nil
		},
	}
}
