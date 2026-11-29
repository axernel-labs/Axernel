package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createProjectSecretsTables() *gormigrate.Migration {
	type ProjectSecret struct {
		ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProjectID        string    `gorm:"type:uuid;not null"`
		Name             string    `gorm:"not null"`
		Description      string    `gorm:"not null"`
		CurrentVersionID *string   `gorm:"type:uuid"`
		CreatedAt        time.Time `gorm:"not null;default:now()"`
		UpdatedAt        time.Time `gorm:"not null;default:now()"`
	}

	type ProjectSecretVersion struct {
		ID              string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProjectSecretID string    `gorm:"type:uuid;not null"`
		Version         int       `gorm:"not null"`
		Keys            []string  `gorm:"type:jsonb;not null"`
		EncryptedData   []byte    `gorm:"type:bytea;not null"`
		CreatedAt       time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611290002_create_project_secrets",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ProjectSecret{}, &ProjectSecretVersion{}); err != nil {
				return fmt.Errorf("create project secret tables: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE project_secret_versions
				ADD CONSTRAINT project_secret_versions_secret_fk
					FOREIGN KEY (project_secret_id) REFERENCES project_secrets(id) ON DELETE CASCADE,
				ADD CONSTRAINT project_secret_versions_secret_id_unique UNIQUE (project_secret_id, id),
				ADD CONSTRAINT project_secret_versions_number_unique UNIQUE (project_secret_id, version)
			`).Error; err != nil {
				return fmt.Errorf("add project secret version constraints: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE project_secrets
				ADD CONSTRAINT project_secrets_project_fk FOREIGN KEY (project_id) REFERENCES projects(id),
				ADD CONSTRAINT project_secrets_current_version_fk
					FOREIGN KEY (id, current_version_id) REFERENCES project_secret_versions(project_secret_id, id)
					DEFERRABLE INITIALLY DEFERRED
			`).Error; err != nil {
				return fmt.Errorf("add project secret constraints: %w", err)
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX project_secrets_project_name_unique
				ON project_secrets (project_id, name)
			`).Error; err != nil {
				return fmt.Errorf("add project secret name uniqueness: %w", err)
			}
			return nil
		},
	}
}
