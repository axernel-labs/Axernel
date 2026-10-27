package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createComputeInstancesTable() *gormigrate.Migration {
	type ComputeInstance struct {
		ID                   string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		Labels               json.RawMessage `gorm:"type:jsonb"`
		Annotations          json.RawMessage `gorm:"type:jsonb"`
		SessionID            string          `gorm:"type:uuid;not null"`
		ProviderID           string          `gorm:"type:uuid;not null"`
		EnvironmentVersionID string          `gorm:"type:uuid;not null"`
		Status               json.RawMessage `gorm:"type:jsonb;not null"`
		DeletionTimestamp    *time.Time
		CreatedAt            time.Time `gorm:"not null;default:now()"`
		UpdatedAt            time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610270003_create_compute_instances",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ComputeInstance{}); err != nil {
				return fmt.Errorf("create compute instances table: %w", err)
			}
			if err := tx.Exec(`
    ALTER TABLE compute_instances
    ADD CONSTRAINT compute_instances_session_fk FOREIGN KEY (session_id) REFERENCES sessions(id),
    ADD CONSTRAINT compute_instances_provider_fk FOREIGN KEY (provider_id) REFERENCES compute_providers(id),
    ADD CONSTRAINT compute_instances_environment_version_fk
     FOREIGN KEY (environment_version_id) REFERENCES environment_versions(id)
   `).Error; err != nil {
				return fmt.Errorf("add compute instance constraints: %w", err)
			}
			if err := tx.Exec(`
    ALTER TABLE sessions
    ADD COLUMN status JSONB NOT NULL DEFAULT '{}'
   `).Error; err != nil {
				return fmt.Errorf("add session status: %w", err)
			}
			return nil
		},
	}
}
