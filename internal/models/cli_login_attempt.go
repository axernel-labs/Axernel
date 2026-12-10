package models

import (
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

type CLILoginAttempt struct {
	DeviceCodeHash string            `gorm:"primaryKey"`
	UserCodeHash   string            `gorm:"not null;uniqueIndex"`
	ExpiresAt      time.Time         `gorm:"not null;index"`
	Approval       *CLILoginApproval `gorm:"type:jsonb;serializer:json"`
	DeclinedAt     *time.Time
}

type CLILoginApproval struct {
	UserID string        `json:"userId"`
	Scope  CLILoginScope `json:"scope"`
}

type CLILoginScope struct {
	OrganisationID     string            `json:"organisationId"`
	ProjectIDs         []string          `json:"projectIds"`
	ProjectGrants      []auth.Permission `json:"projectGrants"`
	OrganisationGrants []auth.Permission `json:"organisationGrants"`
}
