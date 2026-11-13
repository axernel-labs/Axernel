package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createMCPConnectionsTable() *gormigrate.Migration {
	type MCPConnection struct {
		ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID          string `gorm:"type:uuid;not null"`
		Name           string `gorm:"not null"`
		Description    string
		EndpointURL    string          `gorm:"not null"`
		Transport      string          `gorm:"not null"`
		Authentication json.RawMessage `gorm:"type:jsonb;not null"`
		CreatedAt      time.Time       `gorm:"not null;default:now()"`
		UpdatedAt      time.Time       `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611120001_create_mcp_connections",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&MCPConnection{}); err != nil {
				return fmt.Errorf("create MCP connections table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE mcp_connections
				ADD CONSTRAINT mcp_connections_org_fk
					FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT mcp_connections_org_name_unique
					UNIQUE (org_id, name)
			`).Error; err != nil {
				return fmt.Errorf("add MCP connection constraints: %w", err)
			}

			return nil
		},
	}
}
