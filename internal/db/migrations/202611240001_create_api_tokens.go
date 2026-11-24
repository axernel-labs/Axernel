package migrations

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createAPITokensTables() *gormigrate.Migration {
	type APIToken struct {
		ID                 string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID              string          `gorm:"type:uuid;not null;index:api_tokens_org_owner_idx"`
		OwnerUserID        string          `gorm:"type:uuid;not null;index:api_tokens_org_owner_idx"`
		Name               string          `gorm:"not null"`
		SecretHash         string          `gorm:"not null;uniqueIndex"`
		DisplayPrefix      string          `gorm:"not null"`
		ProjectGrants      json.RawMessage `gorm:"type:jsonb;not null"`
		OrganisationGrants json.RawMessage `gorm:"type:jsonb;not null"`
		ExpiresAt          *time.Time
		RevokedAt          *time.Time
		CreatedAt          time.Time `gorm:"not null;default:now()"`
	}
	type APITokenProjectScope struct {
		TokenID   string `gorm:"type:uuid;primaryKey"`
		ProjectID string `gorm:"type:uuid;primaryKey;index"`
	}

	return &gormigrate.Migration{
		ID: "202611240001_create_api_tokens",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&APIToken{}, &APITokenProjectScope{}); err != nil {
				return fmt.Errorf("create api token tables: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE api_tokens
				ADD CONSTRAINT api_tokens_org_fk FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT api_tokens_owner_user_fk FOREIGN KEY (owner_user_id) REFERENCES users(id)
			`).Error; err != nil {
				return fmt.Errorf("add api token foreign keys: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE api_token_project_scopes
				ADD CONSTRAINT api_token_project_scopes_token_fk FOREIGN KEY (token_id) REFERENCES api_tokens(id),
				ADD CONSTRAINT api_token_project_scopes_project_fk FOREIGN KEY (project_id) REFERENCES projects(id)
			`).Error; err != nil {
				return fmt.Errorf("add api token project scope foreign keys: %w", err)
			}
			return nil
		},
	}
}
