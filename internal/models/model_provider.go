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
	CredentialSecretID string              `gorm:"type:uuid;not null"`
	Generation         int64               `gorm:"not null;default:1"`
	Status             ModelProviderStatus `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type ModelProviderStatus struct {
	GatewayProviderName string             `json:"gatewayProviderName,omitempty"`
	GatewayKeyID        string             `json:"gatewayKeyId,omitempty"`
	Conditions          []metav1.Condition `json:"conditions,omitempty"`
}

const ModelProviderGatewaySyncedCondition = "GatewaySynced"

const (
	ModelProviderReasonSyncPending = "SyncPending"
	ModelProviderReasonSyncFailed  = "SyncFailed"
	ModelProviderReasonSynced      = "Synced"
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

func (p ModelProvider) IsPlatformManaged() bool {
	return p.OrgID == nil
}
