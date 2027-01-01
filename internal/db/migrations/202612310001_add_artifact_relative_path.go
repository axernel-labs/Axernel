package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addArtifactRelativePath() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612310001_add_artifact_relative_path",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE artifacts ADD COLUMN relative_path TEXT NOT NULL
			`).Error; err != nil {
				return fmt.Errorf("add artifact relative path: %w", err)
			}
			return nil
		},
	}
}
