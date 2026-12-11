package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionProjectIndex() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612110003_add_session_project_index",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE INDEX sessions_project_created_at ON sessions (project_id, created_at, id)
			`).Error; err != nil {
				return fmt.Errorf("add session project index: %w", err)
			}
			return nil
		},
	}
}
