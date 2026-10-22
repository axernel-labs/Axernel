package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createProjectMembershipsTable() *gormigrate.Migration {
	type ProjectMembership struct {
		ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrgID     string    `gorm:"type:uuid;not null"`
		ProjectID string    `gorm:"type:uuid;not null"`
		UserID    string    `gorm:"type:uuid;not null"`
		Role      string    `gorm:"not null"`
		CreatedAt time.Time `gorm:"not null;default:now()"`
		UpdatedAt time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610140003_create_project_memberships",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&ProjectMembership{}); err != nil {
				return fmt.Errorf("create project memberships table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE project_memberships
				ADD CONSTRAINT project_memberships_project_owner_fk
					FOREIGN KEY (org_id, project_id) REFERENCES projects(org_id, id),
				ADD CONSTRAINT project_memberships_org_member_fk
					FOREIGN KEY (org_id, user_id) REFERENCES organisation_memberships(organisation_id, user_id),
				ADD CONSTRAINT project_memberships_project_user_unique UNIQUE (project_id, user_id)
			`).Error; err != nil {
				return fmt.Errorf("add project membership constraints: %w", err)
			}
			return nil
		},
	}
}
