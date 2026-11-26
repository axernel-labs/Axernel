package models

import "time"

type Environment struct {
	ID               string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID        *string `gorm:"type:uuid"`
	Name             string
	Description      string
	CurrentVersionID *string `gorm:"type:uuid"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CurrentVersion   *EnvironmentVersion `gorm:"foreignKey:CurrentVersionID"`
}

func (e Environment) IsPlatform() bool {
	return e.ProjectID == nil
}

type EnvironmentVersion struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EnvironmentID string `gorm:"type:uuid;not null"`
	Version       int
	Spec          EnvironmentSpec `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt     time.Time
}

type EnvironmentSpec struct {
	Image     string            `json:"image"`
	Resources ComputeResources  `json:"resources"`
	Variables map[string]string `json:"variables,omitempty"`
	Tools     []EnvironmentTool `json:"tools,omitempty"`
}

type ComputeResources struct {
	CPU       int32 `json:"cpu"`
	MemoryMiB int32 `json:"memoryMiB"`
}

type EnvironmentTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
