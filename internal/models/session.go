package models

import "time"

type Session struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID         string `gorm:"type:uuid;not null"`
	AgentVersionID    string `gorm:"type:uuid;not null"`
	ComputeProviderID string `gorm:"type:uuid;not null"`
	Name              string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
