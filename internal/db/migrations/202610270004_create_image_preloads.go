package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createImagePreloadsTable() *gormigrate.Migration {
	type ImagePreload struct {
		ID         string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProviderID string          `gorm:"type:uuid;not null"`
		Image      string          `gorm:"not null"`
		Status     json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt  time.Time       `gorm:"not null;default:now()"`
		UpdatedAt  time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610270004_create_image_preloads",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ImagePreload{}); err != nil {
				return fmt.Errorf("create image preloads table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE image_preloads
				ADD CONSTRAINT image_preloads_provider_fk
					FOREIGN KEY (provider_id) REFERENCES compute_providers(id),
				ADD CONSTRAINT image_preloads_provider_image_unique
					UNIQUE (provider_id, image)
			`).Error; err != nil {
				return fmt.Errorf("add image preload constraints: %w", err)
			}

			return nil
		},
	}
}
