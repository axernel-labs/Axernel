package models

import "time"

type ProjectSecret struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID        string `gorm:"type:uuid;not null"`
	Name             string
	Description      string
	CurrentVersionID *string `gorm:"type:uuid"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CurrentVersion   *ProjectSecretVersion `gorm:"foreignKey:CurrentVersionID"`
}

type ProjectSecretVersion struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectSecretID string `gorm:"type:uuid;not null"`
	Version         int
	Keys            SecretKeys `gorm:"type:jsonb"`
	EncryptedData   []byte
	CreatedAt       time.Time
}

// EnvironmentSecret binds one key of a pinned project secret version to an
// environment variable in the agent's sandbox.
type EnvironmentSecret struct {
	Variable        string `json:"variable"` // e.g. GITHUB_TOKEN
	SecretID        string `json:"secretId"`
	SecretVersionID string `json:"secretVersionId"` // the pinned version the supervisor decrypts
	Version         int32  `json:"version"`         // that version's number, shown in the API
	Key             string `json:"key"`             // a key in that version's data
}
