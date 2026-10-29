package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createArtifactsTable() *gormigrate.Migration {
	type Artifact struct {
		ID                          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		RunID                       string `gorm:"type:uuid;not null"`
		Name                        string `gorm:"not null"`
		SourcePathInComputeInstance string `gorm:"not null"`
		MediaType                   string
		StorageKey                  string `gorm:"not null"`
		SizeBytes                   *int64
		SHA256                      string
		State                       string    `gorm:"not null"`
		CreatedAt                   time.Time `gorm:"not null;default:now()"`
		PublishedAt                 *time.Time
	}

	return &gormigrate.Migration{
		ID: "202610280004_create_artifacts",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Artifact{}); err != nil {
				return fmt.Errorf("create artifacts table: %w", err)
			}
			if err := tx.Exec(`
				ALTER TABLE artifacts
				ADD CONSTRAINT artifacts_run_fk FOREIGN KEY (run_id) REFERENCES runs(id)
			`).Error; err != nil {
				return fmt.Errorf("add artifact run constraint: %w", err)
			}
			if err := tx.Exec(`
				CREATE UNIQUE INDEX artifacts_run_name
				ON artifacts (run_id, name)
			`).Error; err != nil {
				return fmt.Errorf("add artifact name uniqueness: %w", err)
			}
			return nil
		},
	}
}
