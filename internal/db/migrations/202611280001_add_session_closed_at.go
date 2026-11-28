package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addSessionClosedAt() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611280001_add_session_closed_at",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`ALTER TABLE sessions ADD COLUMN closed_at TIMESTAMPTZ`).Error; err != nil {
				return fmt.Errorf("add session closed at: %w", err)
			}
			return nil
		},
	}
}
