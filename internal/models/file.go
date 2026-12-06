package models

import (
	"path"
	"time"
)

type File struct {
	ID         string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID      string  `gorm:"type:uuid;not null"`
	ProjectID  *string `gorm:"type:uuid"`
	Name       string  `gorm:"not null"`
	MediaType  string  `gorm:"not null"`
	StorageKey string  `gorm:"not null"`
	SizeBytes  int64   `gorm:"not null"`
	SHA256     string  `gorm:"column:sha256;not null"`
	CreatedAt  time.Time
}

func FileStorageKey(orgID string, fileID string) string {
	return path.Join(orgID, "files", fileID)
}
