package models

import (
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ModelAPIFormat string

const (
	ModelAPIFormatOpenAIChatCompletions ModelAPIFormat = "openai-chat-completions"
	ModelAPIFormatAnthropicMessages     ModelAPIFormat = "anthropic-messages"
)

type ModelProvider struct {
	ID                 string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID              *string `gorm:"type:uuid"` // Nil means platform-owned.
	Name               string
	APIFormat          ModelAPIFormat
	BaseURL            string
	CredentialSecretID *string             `gorm:"type:uuid"`
	Generation         int64               `gorm:"not null;default:1"`
	Status             ModelProviderStatus `gorm:"type:jsonb;serializer:json;not null"`
	DeletionTimestamp  *time.Time
	DeletedAt          *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (p ModelProvider) IsRetired() bool {
	return p.DeletionTimestamp != nil
}

func (p ModelProvider) IsOwnedByOrganisation(orgID string) bool {
	return p.OrgID != nil && *p.OrgID == orgID
}

func (p ModelProvider) IsVisibleToOrganisation(orgID string) bool {
	return p.IsPlatformManaged() || p.IsOwnedByOrganisation(orgID)
}

type ModelProviderStatus struct {
	GatewayProviderName string             `json:"gatewayProviderName,omitempty"`
	GatewayKeyID        string             `json:"gatewayKeyId,omitempty"`
	Conditions          []metav1.Condition `json:"conditions,omitempty"`
}

const ModelProviderGatewaySyncedCondition = "GatewaySynced"

const (
	ModelProviderReasonSyncPending  = "SyncPending"
	ModelProviderReasonSyncFailed   = "SyncFailed"
	ModelProviderReasonSyncRejected = "SyncRejected"
	ModelProviderReasonSynced       = "Synced"
)

func (p ModelProvider) IsGatewaySynced() bool {
	condition := meta.FindStatusCondition(
		p.Status.Conditions,
		ModelProviderGatewaySyncedCondition,
	)

	return condition != nil &&
		condition.Status == metav1.ConditionTrue &&
		condition.ObservedGeneration == p.Generation
}

const ModelProviderCredentialsVerifiedCondition = "CredentialsVerified"

const (
	ModelProviderReasonCredentialsAccepted      = "CredentialsAccepted"
	ModelProviderReasonCredentialsRejected      = "CredentialsRejected"
	ModelProviderReasonCredentialsCheckRetrying = "CredentialsCheckRetrying"
	ModelProviderReasonCredentialsUnchecked     = "CredentialsUnchecked"
)

func (p ModelProvider) HasCredentialsResult() bool {
	condition := meta.FindStatusCondition(
		p.Status.Conditions,
		ModelProviderCredentialsVerifiedCondition,
	)

	return condition != nil &&
		condition.ObservedGeneration == p.Generation &&
		condition.Reason != ModelProviderReasonCredentialsCheckRetrying
}

func (p ModelProvider) IsPlatformManaged() bool {
	return p.OrgID == nil
}
