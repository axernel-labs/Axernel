package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createOrganisationsTable() *gormigrate.Migration {
	// Keep the migration schema independent of future application model changes.
	type Organisation struct {
		ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		Name      string    `gorm:"not null"`
		CreatedAt time.Time `gorm:"not null;default:now()"`
		UpdatedAt time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610100001_create_organisations",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Organisation{}); err != nil {
				return fmt.Errorf("create organisations table: %w", err)
			}
			return nil
		},
	}
}
