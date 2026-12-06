package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createSkillBundlesTables() *gormigrate.Migration {
	type SkillBundle struct {
		ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID            string `gorm:"type:uuid;not null"`
		Name             string `gorm:"not null"`
		Description      string
		CurrentVersionID *string   `gorm:"type:uuid"`
		CreatedAt        time.Time `gorm:"not null;default:now()"`
		UpdatedAt        time.Time `gorm:"not null;default:now()"`
	}

	type SkillBundleVersion struct {
		ID                  string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		SkillBundleID       string    `gorm:"type:uuid;not null"`
		Version             int       `gorm:"not null"`
		SourceType          string    `gorm:"not null"`
		SourceInlineFileID  *string   `gorm:"type:uuid"`
		SourceArchiveFileID *string   `gorm:"type:uuid"`
		SourceGitHubURL     *string   `gorm:"column:source_github_url"`
		SourceGitHubRef     *string   `gorm:"column:source_github_ref"`
		SourceGitHubPath    *string   `gorm:"column:source_github_path"`
		CreatedAt           time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611170001_create_skill_bundles",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&SkillBundle{}, &SkillBundleVersion{}); err != nil {
				return fmt.Errorf("create skill bundle tables: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE skill_bundle_versions
				ADD CONSTRAINT skill_bundle_versions_bundle_fk
					FOREIGN KEY (skill_bundle_id) REFERENCES skill_bundles(id),
				ADD CONSTRAINT skill_bundle_versions_bundle_id_unique
					UNIQUE (skill_bundle_id, id),
				ADD CONSTRAINT skill_bundle_versions_number_unique
					UNIQUE (skill_bundle_id, version),
				ADD CONSTRAINT skill_bundle_versions_number_positive
					CHECK (version > 0),
				ADD CONSTRAINT skill_bundle_versions_inline_file_fk
					FOREIGN KEY (source_inline_file_id) REFERENCES files(id),
				ADD CONSTRAINT skill_bundle_versions_archive_file_fk
					FOREIGN KEY (source_archive_file_id) REFERENCES files(id)
			`).Error; err != nil {
				return fmt.Errorf("add skill bundle version constraints: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE skill_bundle_versions
				ADD CONSTRAINT skill_bundle_versions_source_check CHECK (
					CASE source_type
						WHEN 'inline' THEN
							source_inline_file_id IS NOT NULL
							AND source_archive_file_id IS NULL
							AND source_github_url IS NULL
							AND source_github_ref IS NULL
							AND source_github_path IS NULL
						WHEN 'archive' THEN
							source_archive_file_id IS NOT NULL
							AND source_inline_file_id IS NULL
							AND source_github_url IS NULL
							AND source_github_ref IS NULL
							AND source_github_path IS NULL
						WHEN 'github' THEN
							source_inline_file_id IS NULL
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

			if err := tx.Exec(`
				ALTER TABLE skill_bundles
				ADD CONSTRAINT skill_bundles_org_fk
					FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT skill_bundles_org_name_unique
					UNIQUE (org_id, name),
				ADD CONSTRAINT skill_bundles_current_version_fk
					FOREIGN KEY (id, current_version_id)
					REFERENCES skill_bundle_versions(skill_bundle_id, id)
			`).Error; err != nil {
				return fmt.Errorf("add skill bundle constraints: %w", err)
			}

			return nil
		},
	}
}
