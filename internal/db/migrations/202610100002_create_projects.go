package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createProjectsTable() *gormigrate.Migration {
	type Project struct {
		ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID     string    `gorm:"type:uuid;not null"`
		Name      string    `gorm:"not null"`
		CreatedAt time.Time `gorm:"not null;default:now()"`
		UpdatedAt time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610100002_create_projects",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Project{}); err != nil {
				return fmt.Errorf("create projects table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE projects
				ADD CONSTRAINT projects_org_fk FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT projects_org_id_unique UNIQUE (org_id, id)
			`).Error; err != nil {
				return fmt.Errorf("add project ownership constraints: %w", err)
			}
			return nil
		},
	}
}
