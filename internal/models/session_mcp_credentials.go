package models

import "time"

type SessionMCPCredentials struct {
	ID              string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID       string  `gorm:"type:uuid;not null"`
	ConnectionID    string  `gorm:"type:uuid;not null"`
	AuthorizationID *string `gorm:"type:uuid"`
	HeadersSecretID *string `gorm:"type:uuid"`
	CreatedAt       time.Time
}
