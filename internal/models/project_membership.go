package models

import (
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

type ProjectMembership struct {
	ID        string           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID     string           `gorm:"type:uuid;not null"`
	ProjectID string           `gorm:"type:uuid;not null"`
	UserID    string           `gorm:"type:uuid;not null"`
	Role      auth.ProjectRole `gorm:"not null"`
	User      *User            `gorm:"foreignKey:UserID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
