package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addProjectCheckpointRetention() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612240001_add_project_checkpoint_retention",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE projects ADD COLUMN checkpoint_retention_count INTEGER
					NOT NULL DEFAULT 3 CHECK (checkpoint_retention_count >= 0)
			`).Error; err != nil {
				return fmt.Errorf("add project checkpoint retention: %w", err)
			}
			return nil
		},
	}
}
