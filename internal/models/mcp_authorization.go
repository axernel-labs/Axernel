package models

import (
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type MCPAuthorization struct {
	ID                 string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID          string  `gorm:"type:uuid;not null"`
	ConnectionID       string  `gorm:"type:uuid;not null"`
	Name               string  `gorm:"not null"`
	CredentialSecretID *string `gorm:"type:uuid"`
	Revision           int64   `gorm:"not null;default:1"`

	Status            MCPAuthorizationStatus `gorm:"type:jsonb;serializer:json;not null"`
	DeletionTimestamp *time.Time
	DeletedAt         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type MCPAuthorizationStatus struct {
	GatewayRegistrationID string                     `json:"gatewayRegistrationId,omitempty"`
	OAuthFlow             *MCPAuthorizationOAuthFlow `json:"oauthFlow,omitempty"`
	LastVerifiedAt        *time.Time                 `json:"lastVerifiedAt,omitempty"`
	Conditions            []metav1.Condition         `json:"conditions,omitempty"`
}

// stores the oauth flow details for the mcp authorization.
type MCPAuthorizationOAuthFlow struct {
	OAuthConfigID    string    `json:"oauthConfigId"`
	RegistrationID   string    `json:"registrationId"`
	AuthorizationURL string    `json:"authorizationUrl"`
	ExpiresAt        time.Time `json:"expiresAt"`
}

const MCPAuthorizationReadyCondition = "Ready"

const (
	MCPAuthorizationReasonVerificationPending = "VerificationPending"
	MCPAuthorizationReasonAwaitingConsent     = "AwaitingConsent"
	MCPAuthorizationReasonConsentExpired      = "ConsentExpired"
	MCPAuthorizationReasonConsentFailed       = "ConsentFailed"
	MCPAuthorizationReasonDiscoverySucceeded  = "DiscoverySucceeded"
	MCPAuthorizationReasonDiscoveryFailed     = "DiscoveryFailed"
)

func MCPOAuthRegistrationName(authorizationID string) string {
	return "axernel_oauth_" + strings.ReplaceAll(authorizationID, "-", "")
}
