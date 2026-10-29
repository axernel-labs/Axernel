package models

import "time"

type Artifact struct {
	ID                          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	RunID                       string `gorm:"type:uuid;not null"`
	Name                        string `gorm:"not null"`
	SourcePathInComputeInstance string `gorm:"not null"`
	MediaType                   string
	StorageKey                  string `gorm:"not null"`
	SizeBytes                   *int64
	SHA256                      string
	State                       ArtifactState `gorm:"not null"`
	CreatedAt                   time.Time
	PublishedAt                 *time.Time
}

type ArtifactState string

const (
	ArtifactPending   ArtifactState = "Pending"
	ArtifactAvailable ArtifactState = "Available"
)
