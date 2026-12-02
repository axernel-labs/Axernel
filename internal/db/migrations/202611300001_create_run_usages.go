package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createRunUsagesTable() *gormigrate.Migration {
	type RunUsage struct {
		RunID                 string `gorm:"type:uuid;primaryKey"`
		SessionID             string `gorm:"type:uuid;not null"`
		ProjectID             string `gorm:"type:uuid;not null"`
		ConfiguredModelID     string `gorm:"type:uuid;not null"`
		GatewayVirtualKeyID   *string
		State                 string `gorm:"not null"`
		UnavailableReason     *string
		InputTokens           int64 `gorm:"not null;default:0"`
		CacheReadInputTokens  int64 `gorm:"not null;default:0"`
		CacheWriteInputTokens int64 `gorm:"not null;default:0"`
		OutputTokens          int64 `gorm:"not null;default:0"`
		ReasoningOutputTokens int64 `gorm:"not null;default:0"`
		Requests              int64 `gorm:"not null;default:0"`
		FailedRequests        int64 `gorm:"not null;default:0"`
		CostUSD               *float64
		RecordedAt            *time.Time
		CreatedAt             time.Time `gorm:"not null;default:now()"`
		UpdatedAt             time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611300001_create_run_usages",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&RunUsage{}); err != nil {
				return fmt.Errorf("create run usages table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE run_usages
				ADD CONSTRAINT run_usages_run_fk FOREIGN KEY (run_id) REFERENCES runs(id),
				ADD CONSTRAINT run_usages_session_fk FOREIGN KEY (session_id) REFERENCES sessions(id),
				ADD CONSTRAINT run_usages_project_fk FOREIGN KEY (project_id) REFERENCES projects(id),
				ADD CONSTRAINT run_usages_configured_model_fk
					FOREIGN KEY (configured_model_id) REFERENCES configured_models(id)
			`).Error; err != nil {
				return fmt.Errorf("add run usage constraints: %w", err)
			}

			if err := tx.Exec(`
				CREATE INDEX run_usages_pending ON run_usages (run_id) WHERE state = 'pending'
			`).Error; err != nil {
				return fmt.Errorf("add pending run usage index: %w", err)
			}

			if err := tx.Exec(`
				CREATE INDEX run_usages_session_id ON run_usages (session_id)
			`).Error; err != nil {
				return fmt.Errorf("add run usage session index: %w", err)
			}
			return nil
		},
	}
}
