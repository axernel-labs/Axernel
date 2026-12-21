package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func storeInlineSkillContent() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202612170001_store_inline_skill_content",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				UPDATE skill_bundle_versions
				SET source_type = 'archive',
				    source_archive_file_id = source_inline_file_id,
				    source_inline_file_id = NULL
				WHERE source_type = 'inline'
			`).Error; err != nil {
				return fmt.Errorf("preserve existing inline skills as archives: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE skill_bundle_versions
				DROP CONSTRAINT skill_bundle_versions_source_check,
				DROP COLUMN source_inline_file_id,
				ADD COLUMN source_inline_content TEXT
			`).Error; err != nil {
				return fmt.Errorf("replace inline skill file with content: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE skill_bundle_versions
				ADD CONSTRAINT skill_bundle_versions_source_check CHECK (
					CASE source_type
						WHEN 'inline' THEN
							source_inline_content IS NOT NULL
							AND source_archive_file_id IS NULL
							AND source_github_url IS NULL
							AND source_github_ref IS NULL
							AND source_github_path IS NULL
						WHEN 'archive' THEN
							source_archive_file_id IS NOT NULL
							AND source_inline_content IS NULL
							AND source_github_url IS NULL
							AND source_github_ref IS NULL
							AND source_github_path IS NULL
						WHEN 'github' THEN
							source_inline_content IS NULL
							AND source_archive_file_id IS NULL
							AND source_github_url IS NOT NULL
							AND source_github_ref IS NOT NULL
							AND btrim(source_github_url) <> ''
							AND btrim(source_github_ref) <> ''
						ELSE false
					END
				)
			`).Error; err != nil {
				return fmt.Errorf("add skill bundle source constraint: %w", err)
			}
			return nil
		},
	}
}
