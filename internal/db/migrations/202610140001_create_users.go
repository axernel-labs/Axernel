package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createUsersTable() *gormigrate.Migration {
	type User struct {
		ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		Name      string    `gorm:"not null"`
		Email     string    `gorm:"not null;uniqueIndex"`
		CreatedAt time.Time `gorm:"not null;default:now()"`
		UpdatedAt time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610140001_create_users",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&User{}); err != nil {
				return fmt.Errorf("create users table: %w", err)
			}
			return nil
		},
	}
}
