package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createConfiguredModelsTable() *gormigrate.Migration {
	type ConfiguredModel struct {
		ID         string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProviderID string          `gorm:"type:uuid;not null"`
		ModelID    string          `gorm:"not null"`
		Name       string          `gorm:"not null"`
		Spec       json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt  time.Time       `gorm:"not null;default:now()"`
		UpdatedAt  time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610100005_create_configured_models",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ConfiguredModel{}); err != nil {
				return fmt.Errorf("create configured models table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE configured_models
				ADD CONSTRAINT configured_models_provider_fk FOREIGN KEY (provider_id) REFERENCES model_providers(id)
			`).Error; err != nil {
				return fmt.Errorf("add configured model provider reference: %w", err)
			}
			return nil
		},
	}
}
