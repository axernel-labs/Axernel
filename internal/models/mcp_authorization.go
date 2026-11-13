package models

import (
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type MCPAuthorization struct {
	ID                 string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID          string  `gorm:"type:uuid;not null"`
	ConnectionID       string  `gorm:"type:uuid;not null"`
	Name               string  `gorm:"not null"`
	CredentialSecretID *string `gorm:"type:uuid"`
	CredentialRevision int64   `gorm:"not null;default:1"`

	Status    MCPAuthorizationStatus `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type MCPAuthorizationStatus struct {
	GatewayRegistrationID string             `json:"gatewayRegistrationId,omitempty"`
	LastVerifiedAt        *time.Time         `json:"lastVerifiedAt,omitempty"`
	Conditions            []metav1.Condition `json:"conditions,omitempty"`
}

const MCPAuthorizationReadyCondition = "Ready"

const (
	MCPAuthorizationReasonVerificationPending = "VerificationPending"
	MCPAuthorizationReasonDiscoverySucceeded  = "DiscoverySucceeded"
	MCPAuthorizationReasonDiscoveryFailed     = "DiscoveryFailed"
)
