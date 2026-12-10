package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createCLILoginAttemptsTable() *gormigrate.Migration {
	type CLILoginAttempt struct {
		DeviceCodeHash string    `gorm:"primaryKey"`
		UserCodeHash   string    `gorm:"not null;uniqueIndex"`
		ExpiresAt      time.Time `gorm:"not null;index"`
		Approval       []byte    `gorm:"type:jsonb"`
		DeclinedAt     *time.Time
	}

	return &gormigrate.Migration{
		ID: "202612090001_create_cli_login_attempts",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&CLILoginAttempt{}); err != nil {
				return fmt.Errorf("create CLI login attempts table: %w", err)
			}
			return nil
		},
	}
}
