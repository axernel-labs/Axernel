package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createRefreshTokensTable() *gormigrate.Migration {
	type RefreshToken struct {
		ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		UserID    string    `gorm:"type:uuid;not null;index"`
		TokenHash string    `gorm:"not null;uniqueIndex"`
		ExpiresAt time.Time `gorm:"not null"`
		CreatedAt time.Time `gorm:"not null;default:now()"`
		RevokedAt *time.Time
	}

	return &gormigrate.Migration{
		ID: "202611220002_create_refresh_tokens",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&RefreshToken{}); err != nil {
				return fmt.Errorf("create refresh tokens table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE refresh_tokens
				ADD CONSTRAINT refresh_tokens_user_fk FOREIGN KEY (user_id) REFERENCES users(id)
			`).Error; err != nil {
				return fmt.Errorf("add refresh token user foreign key: %w", err)
			}
			return nil
		},
	}
}
