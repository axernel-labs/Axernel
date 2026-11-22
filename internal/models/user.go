package models

import "time"

type User struct {
	ID           string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name         string `gorm:"not null"`
	Email        string `gorm:"not null;uniqueIndex"`
	PasswordHash *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
