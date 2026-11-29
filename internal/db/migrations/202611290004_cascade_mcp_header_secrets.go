package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func cascadeMCPHeaderSecrets() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611290004_cascade_mcp_header_secrets",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE session_mcp_credentials
				DROP CONSTRAINT session_mcp_credentials_headers_secret_fk,
				ADD CONSTRAINT session_mcp_credentials_headers_secret_fk
					FOREIGN KEY (headers_secret_id) REFERENCES organisation_secrets(id) ON DELETE CASCADE
			`).Error; err != nil {
				return fmt.Errorf("cascade session MCP header secrets: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE run_mcp_credentials
				DROP CONSTRAINT run_mcp_credentials_headers_secret_fk,
				ADD CONSTRAINT run_mcp_credentials_headers_secret_fk
					FOREIGN KEY (headers_secret_id) REFERENCES organisation_secrets(id) ON DELETE CASCADE
			`).Error; err != nil {
				return fmt.Errorf("cascade run MCP header secrets: %w", err)
			}
			return nil
		},
	}
}
