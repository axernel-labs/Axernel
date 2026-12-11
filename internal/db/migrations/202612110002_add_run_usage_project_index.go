package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addRunUsageProjectIndex() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612110002_add_run_usage_project_index",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE INDEX run_usages_project_id ON run_usages (project_id)
			`).Error; err != nil {
				return fmt.Errorf("add run usage project index: %w", err)
			}
			return nil
		},
	}
}
