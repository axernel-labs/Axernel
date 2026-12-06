package migrations

import (
	"fmt"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addRunCancellationRequestedAt() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611170002_add_run_cancellation_requested_at",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`ALTER TABLE runs ADD COLUMN cancellation_requested_at TIMESTAMPTZ`).Error; err != nil {
				return fmt.Errorf("add run cancellation request: %w", err)
			}
			return nil
		},
	}
}
