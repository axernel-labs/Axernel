package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createEnvironmentsTables() *gormigrate.Migration {
	type Environment struct {
		ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProjectID        *string   `gorm:"type:uuid"`
		Name             string    `gorm:"not null"`
		Description      string    `gorm:"not null"`
		CurrentVersionID string    `gorm:"type:uuid;not null"`
		CreatedAt        time.Time `gorm:"not null;default:now()"`
		UpdatedAt        time.Time `gorm:"not null;default:now()"`
	}

	type EnvironmentVersion struct {
		ID            string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		EnvironmentID string          `gorm:"type:uuid;not null"`
		Version       int             `gorm:"not null"`
		Spec          json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt     time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610220001_create_environments",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Environment{}, &EnvironmentVersion{}); err != nil {
				return fmt.Errorf("create environment tables: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE environment_versions
				ADD CONSTRAINT environment_versions_environment_fk
					FOREIGN KEY (environment_id) REFERENCES environments(id),
				ADD CONSTRAINT environment_versions_environment_id_unique UNIQUE (environment_id, id),
				ADD CONSTRAINT environment_versions_number_unique UNIQUE (environment_id, version)
			`).Error; err != nil {
				return fmt.Errorf("add environment version constraints: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE environments
				ADD CONSTRAINT environments_project_fk FOREIGN KEY (project_id) REFERENCES projects(id),
				ADD CONSTRAINT environments_current_version_fk
					FOREIGN KEY (id, current_version_id) REFERENCES environment_versions(environment_id, id)
					DEFERRABLE INITIALLY DEFERRED
			`).Error; err != nil {
				return fmt.Errorf("add environment constraints: %w", err)
			}
			return nil
		},
	}
}
