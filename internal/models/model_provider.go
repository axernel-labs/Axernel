package models

import "time"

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
	CredentialSecretID string `gorm:"type:uuid;not null"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (p ModelProvider) IsPlatformManaged() bool {
	return p.OrgID == nil
}
