package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addRunSessionLatestIndex() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611280003_add_run_session_latest_index",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE INDEX runs_session_latest
				ON runs (session_id, created_at DESC, id DESC)
			`).Error; err != nil {
				return fmt.Errorf("add latest session run index: %w", err)
			}
			return nil
		},
	}
}
