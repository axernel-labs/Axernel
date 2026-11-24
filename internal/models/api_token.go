package models

import (
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

type APIToken struct {
	ID                 string                 `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID              string                 `gorm:"type:uuid;not null"`
	OwnerUserID        string                 `gorm:"type:uuid;not null"`
	Name               string                 `gorm:"not null"`
	SecretHash         string                 `gorm:"not null"`
	DisplayPrefix      string                 `gorm:"not null"`
	ProjectGrants      []auth.Permission      `gorm:"type:jsonb;serializer:json;not null"`
	OrganisationGrants []auth.Permission      `gorm:"type:jsonb;serializer:json;not null"`
	ProjectScopes      []APITokenProjectScope `gorm:"foreignKey:TokenID"`
	ExpiresAt          *time.Time
	RevokedAt          *time.Time
	CreatedAt          time.Time
}

type APITokenProjectScope struct {
	TokenID   string `gorm:"type:uuid;primaryKey"`
	ProjectID string `gorm:"type:uuid;primaryKey"`
}

func (token APIToken) ScopedProjectIDs() []string {
	projectIDs := make([]string, 0, len(token.ProjectScopes))
	for _, scope := range token.ProjectScopes {
		projectIDs = append(projectIDs, scope.ProjectID)
	}
	return projectIDs
}
