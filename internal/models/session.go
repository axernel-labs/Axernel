package models

import "time"

type Session struct {
	ID                        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID                 string `gorm:"type:uuid;not null"`
	AgentVersionID            string `gorm:"type:uuid;not null"`
	ComputeProviderID         string `gorm:"type:uuid;not null"`
	CheckpointEnabled         bool   `gorm:"not null"`
	ComputeIdleTimeoutMinutes *int32
	Status                    SessionStatus `gorm:"type:jsonb;serializer:json;not null"`
	Name                      string
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

type SessionStatus struct {
	CurrentComputeInstanceID *string `json:"currentComputeInstanceId,omitempty"`
}
