package models

import (
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ComputeInstance struct {
	ID                string                `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Labels            map[string]string     `gorm:"type:jsonb;serializer:json"`
	Annotations       map[string]string     `gorm:"type:jsonb;serializer:json"`
	Spec              ComputeInstanceSpec   `gorm:"embedded"`
	Status            ComputeInstanceStatus `gorm:"type:jsonb;serializer:json;not null"`
	DeletionTimestamp *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ComputeInstanceSpec struct {
	SessionID            string `gorm:"type:uuid;not null" json:"sessionId"`
	ProviderID           string `gorm:"type:uuid;not null" json:"providerId"`
	EnvironmentVersionID string `gorm:"type:uuid;not null" json:"environmentVersionId"`
}

type ComputeInstanceStatus struct {
	ProviderResourceID string               `json:"providerResourceId,omitempty"`
	Phase              ComputeInstancePhase `json:"phase,omitempty"`
	Conditions         []metav1.Condition   `json:"conditions,omitempty"`
}

type ComputeInstancePhase string

const (
	ComputeInstancePending  ComputeInstancePhase = "Pending"
	ComputeInstanceStarting ComputeInstancePhase = "Starting"
	ComputeInstanceReady    ComputeInstancePhase = "Ready"
	ComputeInstanceFailed   ComputeInstancePhase = "Failed"
	ComputeInstanceDeleting ComputeInstancePhase = "Deleting"
	ComputeInstanceGone     ComputeInstancePhase = "Gone"
)

const ComputeInstanceReadyCondition = "Ready"

const (
	ComputeInstanceReasonStarting = "ProviderInstanceStarting"
	ComputeInstanceReasonRunning  = "ProviderInstanceRunning"
	ComputeInstanceReasonStopped  = "ProviderInstanceStopped"
	ComputeInstanceReasonDeleting = "DeletionRequested"
	ComputeInstanceReasonGone     = "ProviderInstanceAbsent"
)
