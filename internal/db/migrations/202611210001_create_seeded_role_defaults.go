package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createSeededRoleDefaults() *gormigrate.Migration {
	type SeededRoleDefaults struct {
		ID      int    `gorm:"primaryKey"`
		Version int    `gorm:"not null"`
		SHA256  string `gorm:"column:sha256;not null"`
	}

	return &gormigrate.Migration{
		ID: "202611210001_create_seeded_role_defaults",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&SeededRoleDefaults{}); err != nil {
				return fmt.Errorf("create seeded role defaults table: %w", err)
			}
			if err := tx.Create(&SeededRoleDefaults{ID: 1}).Error; err != nil {
				return fmt.Errorf("insert seeded role defaults row: %w", err)
			}
			return nil
		},
	}
}
