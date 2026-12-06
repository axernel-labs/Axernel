package models

import (
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ImagePreload struct {
	ID         string             `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProviderID string             `gorm:"type:uuid;not null"`
	Image      string             `gorm:"not null"`
	Status     ImagePreloadStatus `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ImagePreloadStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

const ImagePreloadReadyCondition = "Ready"

const (
	ImagePreloadReasonPulling        = "Pulling"
	ImagePreloadReasonPullFailed     = "PullFailed"
	ImagePreloadReasonImageAvailable = "ImageAvailable"
)
