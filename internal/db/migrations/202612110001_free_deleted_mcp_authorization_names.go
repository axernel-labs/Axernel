package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func freeDeletedMCPAuthorizationNames() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612110001_free_deleted_mcp_authorization_names",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE mcp_authorizations
				DROP CONSTRAINT mcp_authorizations_project_connection_name_unique
			`).Error; err != nil {
				return fmt.Errorf("drop MCP authorization name constraint: %w", err)
			}
			if err := tx.Exec(`
				-- Deleting rows still appear in lists, so a name is freed only once deletion has finished.
				CREATE UNIQUE INDEX mcp_authorizations_project_connection_name_unique
				ON mcp_authorizations (project_id, connection_id, name)
				WHERE deleted_at IS NULL
			`).Error; err != nil {
				return fmt.Errorf("add MCP authorization name uniqueness: %w", err)
			}
			return nil
		},
	}
}
