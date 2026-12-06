package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func renameMCPAuthorizationRevision() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611140001_rename_mcp_authorization_revision",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE mcp_authorizations
				RENAME COLUMN credential_revision TO revision
			`).Error; err != nil {
				return fmt.Errorf("rename MCP authorization revision: %w", err)
			}
			return nil
		},
	}
}
