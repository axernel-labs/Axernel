package models

import (
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

type LinkedAccount struct {
	ID                string             `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string             `gorm:"type:uuid;not null"`
	Provider          auth.OAuthProvider `gorm:"not null"`
	ProviderAccountID string             `gorm:"not null"`
	ProviderEmail     string             `gorm:"not null"`
	CreatedAt         time.Time
}
