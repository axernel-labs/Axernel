package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createSecretsTable() *gormigrate.Migration {
	type Secret struct {
		ID            string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID         *string `gorm:"type:uuid"`
		ProjectID     *string `gorm:"type:uuid"`
		Name          string  `gorm:"not null"`
		Description   string
		EncryptedData []byte    `gorm:"type:bytea;not null"`
		Keys          []string  `gorm:"type:jsonb;not null"`
		Internal      bool      `gorm:"not null;default:false"`
		CreatedAt     time.Time `gorm:"not null;default:now()"`
		UpdatedAt     time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610100003_create_secrets",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Secret{}); err != nil {
				return fmt.Errorf("create secrets table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE secrets
				ADD CONSTRAINT secrets_org_fk FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT secrets_project_owner_fk FOREIGN KEY (org_id, project_id) REFERENCES projects(org_id, id),
				ADD CONSTRAINT secrets_scope_check CHECK (
					(internal AND project_id IS NULL)
					OR (NOT internal AND org_id IS NOT NULL AND project_id IS NOT NULL)
				)
			`).Error; err != nil {
				return fmt.Errorf("add secret ownership constraints: %w", err)
			}
			return nil
		},
	}
}
