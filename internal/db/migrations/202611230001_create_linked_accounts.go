package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createLinkedAccountsTable() *gormigrate.Migration {
	type LinkedAccount struct {
		ID                string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		UserID            string    `gorm:"type:uuid;not null;index"`
		Provider          string    `gorm:"not null;uniqueIndex:linked_accounts_provider_account_key"`
		ProviderAccountID string    `gorm:"not null;uniqueIndex:linked_accounts_provider_account_key"`
		ProviderEmail     string    `gorm:"not null"`
		CreatedAt         time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611230001_create_linked_accounts",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&LinkedAccount{}); err != nil {
				return fmt.Errorf("create linked accounts table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE linked_accounts
				ADD CONSTRAINT linked_accounts_user_fk FOREIGN KEY (user_id) REFERENCES users(id)
			`).Error; err != nil {
				return fmt.Errorf("add linked account user foreign key: %w", err)
			}
			return nil
		},
	}
}
