package models

import (
	"path"
	"time"
)

type RunCheckpoint struct {
	RunID           string    `gorm:"primaryKey"`
	SessionID       string    `gorm:"not null"`
	StorageKey      string    `gorm:"not null"`
	RunnerSessionID string    `gorm:"not null"`
	SizeBytes       int64     `gorm:"not null"`
	CreatedAt       time.Time `gorm:"not null;default:now()"`
	DeletedAt       *time.Time
}

func CheckpointStorageKey(organisationID string, runID string, computeInstanceID string) string {
	return path.Join(
		organisationID,
		"checkpoints",
		runID,
		computeInstanceID+".tar.gz",
	)
}
