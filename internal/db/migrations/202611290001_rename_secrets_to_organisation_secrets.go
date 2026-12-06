package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func renameSecretsToOrganisationSecrets() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611290001_rename_secrets_to_organisation_secrets",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				ALTER TABLE secrets
				DROP CONSTRAINT secrets_scope_check,
				DROP CONSTRAINT secrets_project_owner_fk,
				DROP COLUMN project_id,
				ADD CONSTRAINT organisation_secrets_owner_check CHECK (internal OR org_id IS NOT NULL)
			`).Error; err != nil {
				return fmt.Errorf("drop secret project ownership: %w", err)
			}

			for _, statement := range []string{
				`ALTER TABLE secrets RENAME TO organisation_secrets`,
				`ALTER TABLE organisation_secrets RENAME CONSTRAINT secrets_pkey TO organisation_secrets_pkey`,
				`ALTER TABLE organisation_secrets RENAME CONSTRAINT secrets_org_fk TO organisation_secrets_org_fk`,
			} {
				if err := tx.Exec(statement).Error; err != nil {
					return fmt.Errorf("rename secrets to organisation secrets: %w", err)
				}
			}
			return nil
		},
	}
}
