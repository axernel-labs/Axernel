package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createSessionsTable() *gormigrate.Migration {
	type Session struct {
		ID             string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProjectID      string    `gorm:"type:uuid;not null"`
		AgentVersionID string    `gorm:"type:uuid;not null"`
		Name           string    `gorm:"not null"`
		CreatedAt      time.Time `gorm:"not null;default:now()"`
		UpdatedAt      time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610260001_create_sessions",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Session{}); err != nil {
				return fmt.Errorf("create sessions table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD CONSTRAINT sessions_project_fk FOREIGN KEY (project_id) REFERENCES projects(id),
				ADD CONSTRAINT sessions_agent_version_fk FOREIGN KEY (agent_version_id) REFERENCES agent_versions(id)
			`).Error; err != nil {
				return fmt.Errorf("add session constraints: %w", err)
			}
			return nil
		},
	}
}
