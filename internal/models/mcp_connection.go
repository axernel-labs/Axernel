package models

import "time"

type MCPConnection struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID       string `gorm:"type:uuid;not null"`
	Name        string `gorm:"not null"`
	Description string
	EndpointURL string `gorm:"not null"`

	Transport      MCPTransport      `gorm:"not null"`
	Authentication MCPAuthentication `gorm:"type:jsonb;serializer:json;not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type MCPTransport string

const MCPTransportStreamableHTTP MCPTransport = "streamable-http"

type MCPAuthenticationType string

const (
	MCPAuthenticationNone    MCPAuthenticationType = "none"
	MCPAuthenticationHeaders MCPAuthenticationType = "headers"
	MCPAuthenticationOAuth   MCPAuthenticationType = "oauth"
)

type MCPAuthentication struct {
	Type    MCPAuthenticationType    `json:"type"`
	Headers *MCPHeaderAuthentication `json:"headers,omitempty"`
	OAuth   *MCPOAuthConfiguration   `json:"oauth,omitempty"`
}

type MCPHeaderAuthentication struct {
	RequiredHeaders []string `json:"requiredHeaders"`
}

const MCPOAuthClientSecretKey = "client_secret"

type MCPOAuthConfiguration struct {
	ClientID         string   `json:"clientId,omitempty"`
	ClientSecretID   *string  `json:"clientSecretId,omitempty"`
	AuthorizationURL string   `json:"authorizationUrl,omitempty"`
	TokenURL         string   `json:"tokenUrl,omitempty"`
	Scopes           []string `json:"scopes,omitempty"`
}
