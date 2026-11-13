package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createSessionMCPCredentialsTable() *gormigrate.Migration {
	type SessionMCPCredentials struct {
		ID              string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		SessionID       string    `gorm:"type:uuid;not null"`
		ConnectionID    string    `gorm:"type:uuid;not null"`
		AuthorizationID *string   `gorm:"type:uuid"`
		HeadersSecretID *string   `gorm:"type:uuid"`
		CreatedAt       time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611130002_create_session_mcp_credentials",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&SessionMCPCredentials{}); err != nil {
				return fmt.Errorf("create session MCP credentials table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE session_mcp_credentials
				ADD CONSTRAINT session_mcp_credentials_session_fk
					FOREIGN KEY (session_id) REFERENCES sessions(id),
				ADD CONSTRAINT session_mcp_credentials_connection_fk
					FOREIGN KEY (connection_id) REFERENCES mcp_connections(id),
				ADD CONSTRAINT session_mcp_credentials_authorization_fk
					FOREIGN KEY (authorization_id) REFERENCES mcp_authorizations(id),
				ADD CONSTRAINT session_mcp_credentials_headers_secret_fk
					FOREIGN KEY (headers_secret_id) REFERENCES secrets(id),
				ADD CONSTRAINT session_mcp_credentials_session_connection_unique
					UNIQUE (session_id, connection_id),
				ADD CONSTRAINT session_mcp_credentials_credential_source_check
					CHECK (
						(authorization_id IS NOT NULL AND headers_secret_id IS NULL)
						OR
						(authorization_id IS NULL AND headers_secret_id IS NOT NULL)
					)
			`).Error; err != nil {
				return fmt.Errorf("add session MCP credentials constraints: %w", err)
			}

			return nil
		},
	}
}
