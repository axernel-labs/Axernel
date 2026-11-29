package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionSecret() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611290003_add_session_secret",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE sessions
				ADD COLUMN secret_id UUID
					REFERENCES organisation_secrets(id) ON DELETE SET NULL
			`).Error; err != nil {
				return fmt.Errorf("add session secret: %w", err)
			}
			if err := tx.Exec(`CREATE INDEX sessions_secret_id_idx ON sessions (secret_id)`).Error; err != nil {
				return fmt.Errorf("index session secret: %w", err)
			}
			return nil
		},
	}
}
