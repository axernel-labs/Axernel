package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createFilesTable() *gormigrate.Migration {
	type File struct {
		ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID      string    `gorm:"type:uuid;not null"`
		ProjectID  *string   `gorm:"type:uuid"`
		Name       string    `gorm:"not null"`
		MediaType  string    `gorm:"not null"`
		StorageKey string    `gorm:"not null"`
		SizeBytes  int64     `gorm:"not null"`
		SHA256     string    `gorm:"column:sha256;not null"`
		CreatedAt  time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202611160001_create_files",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&File{}); err != nil {
				return fmt.Errorf("create files table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE files
				ADD CONSTRAINT files_org_fk
					FOREIGN KEY (org_id) REFERENCES organisations(id),
				ADD CONSTRAINT files_project_owner_fk
					FOREIGN KEY (org_id, project_id) REFERENCES projects(org_id, id),
				ADD CONSTRAINT files_storage_key_unique
					UNIQUE (storage_key),
				ADD CONSTRAINT files_size_nonnegative
					CHECK (size_bytes >= 0)
			`).Error; err != nil {
				return fmt.Errorf("add file constraints: %w", err)
			}

			if err := tx.Exec(`
				CREATE INDEX files_org_project_idx ON files (org_id, project_id)
			`).Error; err != nil {
				return fmt.Errorf("add file ownership index: %w", err)
			}

			return nil
		},
	}
}
