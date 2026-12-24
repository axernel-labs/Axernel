package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createRunCheckpointsTable() *gormigrate.Migration {
	type RunCheckpoint struct {
		RunID           string    `gorm:"type:uuid;primaryKey"`
		SessionID       string    `gorm:"type:uuid;not null"`
		StorageKey      string    `gorm:"not null"`
		RunnerSessionID string    `gorm:"not null"`
		SizeBytes       int64     `gorm:"not null"`
		CreatedAt       time.Time `gorm:"not null;default:now()"`
		DeletedAt       *time.Time
	}

	return &gormigrate.Migration{
		ID: "202612240002_create_run_checkpoints",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&RunCheckpoint{}); err != nil {
				return fmt.Errorf("create run checkpoints table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE run_checkpoints
				ADD CONSTRAINT run_checkpoints_run_fk FOREIGN KEY (run_id) REFERENCES runs(id),
				ADD CONSTRAINT run_checkpoints_session_fk FOREIGN KEY (session_id) REFERENCES sessions(id),
				ADD CONSTRAINT run_checkpoints_size_check CHECK (size_bytes >= 0)
			`).Error; err != nil {
				return fmt.Errorf("add run checkpoint constraints: %w", err)
			}

			if err := tx.Exec(`
				CREATE INDEX run_checkpoints_active
				ON run_checkpoints (session_id, created_at DESC, run_id DESC)
				WHERE deleted_at IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add active run checkpoints index: %w", err)
			}
			return nil
		},
	}
}
