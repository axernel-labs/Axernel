package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createModelUsagePoliciesTable() *gormigrate.Migration {
	type ModelUsagePolicy struct {
		ID            string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID         string          `gorm:"type:uuid;not null"`
		MaxLimitUSD   float64         `gorm:"not null"`
		ResetDuration string          `gorm:"not null"`
		Generation    int64           `gorm:"not null;default:1"`
		Status        json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt     time.Time       `gorm:"not null;default:now()"`
		UpdatedAt     time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610300002_create_model_usage_policies",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ModelUsagePolicy{}); err != nil {
				return fmt.Errorf("create model usage policies table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE model_usage_policies
				ADD CONSTRAINT model_usage_policies_org_fk
					FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT model_usage_policies_org_unique
					UNIQUE (org_id)
			`).Error; err != nil {
				return fmt.Errorf("add model usage policy constraints: %w", err)
			}

			return nil
		},
	}
}
