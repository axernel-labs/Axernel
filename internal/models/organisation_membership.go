package models

import (
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

type OrganisationMembership struct {
	ID             string                `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganisationID string                `gorm:"type:uuid;not null"`
	UserID         string                `gorm:"type:uuid;not null"`
	Role           auth.OrganisationRole `gorm:"not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
