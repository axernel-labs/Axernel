package models

import "time"

type Session struct {
	ID                        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID                 string `gorm:"type:uuid;not null"`
	AgentID                   string `gorm:"type:uuid;not null"`
	AgentVersionID            string `gorm:"type:uuid;not null"`
	ComputeProviderID         string `gorm:"type:uuid;not null"`
	CheckpointEnabled         bool   `gorm:"not null"`
	ComputeIdleTimeoutMinutes *int32
	Status                    SessionStatus     `gorm:"type:jsonb;serializer:json;not null"`
	Metadata                  map[string]string `gorm:"type:jsonb;serializer:json;not null"`
	Attachments               []Attachment      `gorm:"type:jsonb;serializer:json;not null"`
	SecretID                  *string           `gorm:"type:uuid"`
	Name                      string
	ClosedAt                  *time.Time
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

type Attachment struct {
	Name        string `json:"name"`
	MediaType   string `json:"mediaType"`
	FileID      string `json:"fileId"`
	Description string `json:"description,omitempty"`
}

type SessionState string

const (
	SessionStateIdle           SessionState = "idle"
	SessionStateRunning        SessionState = "running"
	SessionStateRequiresAction SessionState = "requires_action"
	SessionStateClosed         SessionState = "closed"
)

type SessionStatus struct {
	RunnerSessionID          *string `json:"runnerSessionId,omitempty"`
	LatestCheckpointRunID    *string `json:"latestCheckpointRunId,omitempty"`
	CurrentComputeInstanceID *string `json:"currentComputeInstanceId,omitempty"`
}
