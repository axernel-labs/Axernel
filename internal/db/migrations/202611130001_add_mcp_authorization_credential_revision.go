package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addMCPAuthorizationCredentialRevision() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611130001_add_mcp_authorization_credential_revision",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE mcp_authorizations
				ADD COLUMN credential_revision BIGINT NOT NULL DEFAULT 1
			`).Error; err != nil {
				return fmt.Errorf("add MCP authorization credential revision: %w", err)
			}
			return nil
		},
	}
}
