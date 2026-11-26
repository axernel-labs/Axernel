package models

import "time"

type ConfiguredModel struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProviderID        string `gorm:"type:uuid;not null"`
	ModelID           string
	Name              string
	Spec              ConfiguredModelSpec `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletionTimestamp *time.Time
	Provider          *ModelProvider `gorm:"foreignKey:ProviderID"`
}

func (m ConfiguredModel) IsPlatformManaged() bool {
	return m.Provider.IsPlatformManaged()
}

func (m ConfiguredModel) IsRetired() bool {
	return m.DeletionTimestamp != nil
}

func (m ConfiguredModel) IsUsable() bool {
	return !m.IsRetired() && !m.Provider.IsRetired()
}

type ConfiguredModelSpec struct {
	ContextWindowLimit     int32             `json:"contextWindowLimit"`
	MaxOutputTokens        *int32            `json:"maxOutputTokens,omitempty"`
	DefaultMaxOutputTokens *int32            `json:"defaultMaxOutputTokens,omitempty"`
	Capabilities           ModelCapabilities `json:"capabilities"`
	DisplayPricing         *DisplayPricing   `json:"displayPricing,omitempty"`
}

type ModelCapabilities struct {
	ToolCalling bool `json:"toolCalling"`
	Streaming   bool `json:"streaming"`
}
type DisplayPricing struct {
	Kind                       DisplayPricingKind `json:"kind"`
	Currency                   string             `json:"currency"`
	InputPerMillionTokens      *string            `json:"inputPerMillionTokens,omitempty"`
	OutputPerMillionTokens     *string            `json:"outputPerMillionTokens,omitempty"`
	CacheReadPerMillionTokens  *string            `json:"cacheReadPerMillionTokens,omitempty"`
	CacheWritePerMillionTokens *string            `json:"cacheWritePerMillionTokens,omitempty"`
}

type DisplayPricingKind string

const (
	DisplayPricingCustomer DisplayPricingKind = "customer"
	DisplayPricingProvider DisplayPricingKind = "provider"
)
