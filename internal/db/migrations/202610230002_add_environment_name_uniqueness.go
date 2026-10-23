package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addEnvironmentNameUniqueness() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202610230002_add_environment_name_uniqueness",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE UNIQUE INDEX environments_platform_name_unique
				ON environments (name) WHERE project_id IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add platform environment name uniqueness: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX environments_project_name_unique
				ON environments (project_id, name) WHERE project_id IS NOT NULL
			`).Error; err != nil {
				return fmt.Errorf("add project environment name uniqueness: %w", err)
			}
			return nil
		},
	}
}
