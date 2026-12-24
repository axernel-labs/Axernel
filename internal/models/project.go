package models

import "time"

type Project struct {
	ID                       string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID                    string `gorm:"type:uuid;not null"`
	Name                     string
	CheckpointRetentionCount *int32 `gorm:"not null;default:3"`
	CreatedAt                time.Time
	UpdatedAt                time.Time
}
