package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createMCPAuthorizationsTable() *gormigrate.Migration {
	type MCPAuthorization struct {
		ID                 string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		ProjectID          string  `gorm:"type:uuid;not null"`
		ConnectionID       string  `gorm:"type:uuid;not null"`
		Name               string  `gorm:"not null"`
		CredentialSecretID *string `gorm:"type:uuid"`

		Status    json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt time.Time       `gorm:"not null;default:now()"`
		UpdatedAt time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611120002_create_mcp_authorizations",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&MCPAuthorization{}); err != nil {
				return fmt.Errorf("create MCP authorizations table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE mcp_authorizations
				ADD CONSTRAINT mcp_authorizations_project_fk
					FOREIGN KEY (project_id) REFERENCES projects(id),
				ADD CONSTRAINT mcp_authorizations_connection_fk
					FOREIGN KEY (connection_id) REFERENCES mcp_connections(id),
				ADD CONSTRAINT mcp_authorizations_secret_fk
					FOREIGN KEY (credential_secret_id) REFERENCES secrets(id),
				ADD CONSTRAINT mcp_authorizations_project_connection_name_unique
					UNIQUE (project_id, connection_id, name)
			`).Error; err != nil {
				return fmt.Errorf("add MCP authorization constraints: %w", err)
			}

			return nil
		},
	}
}
