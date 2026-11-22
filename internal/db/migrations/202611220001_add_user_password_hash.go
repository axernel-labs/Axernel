package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addUserPasswordHash() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611220001_add_user_password_hash",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`ALTER TABLE users ADD COLUMN password_hash TEXT`).Error; err != nil {
				return fmt.Errorf("add user password hash: %w", err)
			}
			return nil
		},
	}
}
