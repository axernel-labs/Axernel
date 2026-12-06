package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addArtifactStatus() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610290001_add_artifact_status",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE artifacts
				ADD COLUMN status JSONB NOT NULL DEFAULT '{}'::jsonb,
				DROP COLUMN state,
				DROP COLUMN size_bytes,
				DROP COLUMN sha256,
				DROP COLUMN published_at
			`).Error; err != nil {
				return fmt.Errorf("add artifact status: %w", err)
			}
			return nil
		},
	}
}
