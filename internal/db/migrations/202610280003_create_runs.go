package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createRunsTable() *gormigrate.Migration {
	type Run struct {
		ID             string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		SessionID      string          `gorm:"type:uuid;not null"`
		IdempotencyKey string          `gorm:"not null"`
		RequestHash    string          `gorm:"not null"`
		Spec           json.RawMessage `gorm:"type:jsonb;not null"`
		Status         json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt      time.Time       `gorm:"not null;default:now()"`
		UpdatedAt      time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610280003_create_runs",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Run{}); err != nil {
				return fmt.Errorf("create runs table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE runs
				ADD CONSTRAINT runs_session_fk FOREIGN KEY (session_id) REFERENCES sessions(id)
			`).Error; err != nil {
				return fmt.Errorf("add run session constraint: %w", err)
			}
			if err := tx.Exec(`
				CREATE UNIQUE INDEX runs_session_idempotency_key
				ON runs (session_id, idempotency_key)
			`).Error; err != nil {
				return fmt.Errorf("add run idempotency uniqueness: %w", err)
			}
			return nil
		},
	}
}
