package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addRunMCPCredentialSource() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611140003_add_run_mcp_credential_source",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE run_mcp_credentials
				ADD COLUMN source TEXT NOT NULL DEFAULT 'run_override',
				ADD CONSTRAINT run_mcp_credentials_source_check
					CHECK (source IN ('session_default', 'run_override'));

				ALTER TABLE run_mcp_credentials
				ALTER COLUMN source DROP DEFAULT
			`).Error; err != nil {
				return fmt.Errorf("add run MCP credential source: %w", err)
			}

			return nil
		},
	}
}
