package models

import "time"

type ComputeProvider struct {
	ID                 string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID              *string `gorm:"type:uuid"`
	Name               string  `gorm:"not null"`
	PreloadImages      bool    `gorm:"not null;default:false"`
	IsDefault          bool    `gorm:"not null;default:false"`
	MaxLifetimeMinutes *int32
	IdleTimeoutMinutes *int32
	Type               ComputeProviderType          `gorm:"not null"`
	CredentialSecretID *string                      `gorm:"type:uuid"`
	ProviderIdentity   *string                      // nil when the provider type has no identity
	Configuration      ComputeProviderConfiguration `gorm:"type:jsonb;serializer:json;not null"`
	DeletionTimestamp  *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (p ComputeProvider) IsPlatformManaged() bool {
	return p.OrgID == nil
}

func (p ComputeProvider) IsOwnedByOrganisation(orgID string) bool {
	return p.OrgID != nil && *p.OrgID == orgID
}

func (p ComputeProvider) IsVisibleToOrganisation(orgID string) bool {
	return p.IsPlatformManaged() || p.IsOwnedByOrganisation(orgID)
}

type ComputeProviderType string

const (
	ComputeProviderDocker      ComputeProviderType = "docker"
	ComputeProviderModal       ComputeProviderType = "modal"
	ComputeProviderOpenSandbox ComputeProviderType = "opensandbox"
)

const (
	ModalCredentialTokenID      = "tokenId"
	ModalCredentialTokenSecret  = "tokenSecret"
	OpenSandboxCredentialAPIKey = "apiKey"
)

const (
	ModalMaxLifetimeMinutes        = 24 * 60
	ModalDefaultIdleTimeoutMinutes = 10
)

type ComputeProviderConfiguration struct {
	Docker      *DockerProviderConfiguration      `json:"docker,omitempty"`
	Modal       *ModalProviderConfiguration       `json:"modal,omitempty"`
	OpenSandbox *OpenSandboxProviderConfiguration `json:"opensandbox,omitempty"`
}

type DockerProviderConfiguration struct {
	Host    string `json:"host"`
	Network string `json:"network,omitempty"`
}

type ModalProviderConfiguration struct {
	AppName     string `json:"appName"`
	Environment string `json:"environment,omitempty"`
}

type OpenSandboxProviderConfiguration struct {
	BaseURL string `json:"baseUrl"`
}
