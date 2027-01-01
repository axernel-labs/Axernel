package models

import (
	"path"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Artifact struct {
	ID                          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	RunID                       string `gorm:"type:uuid;not null"`
	Name                        string `gorm:"not null"`
	RelativePath                string `gorm:"not null"`
	SourcePathInComputeInstance string `gorm:"not null"`
	MediaType                   string
	StorageKey                  string         `gorm:"not null"`
	Status                      ArtifactStatus `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt                   time.Time
}

func (a Artifact) FileName() string {
	return path.Base(a.SourcePathInComputeInstance)
}

type ArtifactStatus struct {
	Phase       ArtifactPhase      `json:"phase"`
	Conditions  []metav1.Condition `json:"conditions,omitempty"`
	SizeBytes   *int64             `json:"sizeBytes,omitempty"`
	SHA256      string             `json:"sha256,omitempty"`
	PublishedAt *time.Time         `json:"publishedAt,omitempty"`
}

type ArtifactPhase string

const (
	ArtifactPending   ArtifactPhase = "Pending"
	ArtifactAvailable ArtifactPhase = "Available"
	ArtifactFailed    ArtifactPhase = "Failed"
)

const ArtifactReadyCondition = "Ready"

const (
	ArtifactReasonPublicationPending = "PublicationPending"
	ArtifactReasonPublicationFailed  = "PublicationFailed"
	ArtifactReasonContentPublished   = "ContentPublished"
)
