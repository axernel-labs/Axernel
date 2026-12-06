package models

import "time"

type RefreshToken struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string `gorm:"type:uuid;not null"`
	TokenHash string `gorm:"not null"`
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
}
