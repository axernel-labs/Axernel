package models

import "time"

type ModelAPIFormat string

const (
	ModelAPIFormatOpenAIChatCompletions ModelAPIFormat = "openai-chat-completions"
	ModelAPIFormatAnthropicMessages     ModelAPIFormat = "anthropic-messages"
)

type ModelProvider struct {
	ID                 string
	OrgID              *string // Nil means platform-owned.
	Name               string
	APIFormat          ModelAPIFormat
	BaseURL            string
	CredentialSecretID string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (p ModelProvider) IsPlatformManaged() bool {
	return p.OrgID == nil
}
