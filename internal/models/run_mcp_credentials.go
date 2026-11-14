package models

import "time"

type RunMCPCredentials struct {
	ID              string              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	RunID           string              `gorm:"type:uuid;not null"`
	ConnectionID    string              `gorm:"type:uuid;not null"`
	Source          MCPCredentialSource `gorm:"not null"`
	AuthorizationID *string             `gorm:"type:uuid"`
	HeadersSecretID *string             `gorm:"type:uuid"`
	CreatedAt       time.Time
}

type MCPCredentialSource string

const (
	MCPCredentialSourceSessionDefault MCPCredentialSource = "session_default"
	MCPCredentialSourceRunOverride    MCPCredentialSource = "run_override"
)
