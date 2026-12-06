package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addMCPAuthorizationDeletion() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611140002_add_mcp_authorization_deletion",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE mcp_authorizations
				ADD COLUMN deletion_timestamp TIMESTAMPTZ,
				ADD COLUMN deleted_at TIMESTAMPTZ
			`).Error; err != nil {
				return fmt.Errorf("add MCP authorization deletion timestamps: %w", err)
			}

			return nil
		},
	}
}
