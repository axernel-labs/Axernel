package migrations

import (
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func createOrganisationMembershipsTable() *gormigrate.Migration {
	type OrganisationMembership struct {
		ID             string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
		OrganisationID string    `gorm:"type:uuid;not null"`
		UserID         string    `gorm:"type:uuid;not null"`
		Role           string    `gorm:"not null"`
		CreatedAt      time.Time `gorm:"not null;default:now()"`
		UpdatedAt      time.Time `gorm:"not null;default:now()"`
	}

	return &gormigrate.Migration{
		ID: "202610140002_create_organisation_memberships",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&OrganisationMembership{}); err != nil {
				return fmt.Errorf("create organisation memberships table: %w", err)
			}

			if err := tx.Exec(`
				ALTER TABLE organisation_memberships
				ADD CONSTRAINT organisation_memberships_org_fk FOREIGN KEY (organisation_id) REFERENCES organisations(id),
				ADD CONSTRAINT organisation_memberships_user_fk FOREIGN KEY (user_id) REFERENCES users(id),
				ADD CONSTRAINT organisation_memberships_org_user_unique UNIQUE (organisation_id, user_id)
			`).Error; err != nil {
				return fmt.Errorf("add organisation membership constraints: %w", err)
			}
			return nil
		},
	}
}
