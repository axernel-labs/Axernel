package models

import (
	"path"
	"time"
)

type CheckpointStrategy string

const (
	CheckpointStrategyNone     CheckpointStrategy = "None"
	CheckpointStrategyArchive  CheckpointStrategy = "Archive"
	CheckpointStrategySnapshot CheckpointStrategy = "Snapshot"
)

type RunCheckpoint struct {
	RunID           string         `gorm:"primaryKey"`
	SessionID       string         `gorm:"not null"`
	RunnerSessionID string         `gorm:"not null"`
	Data            CheckpointData `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt       time.Time      `gorm:"not null;default:now()"`
	DeletedAt       *time.Time
}

type CheckpointData struct {
	Archive *ArchiveCheckpoint `json:"archive,omitempty"`
	Modal   *ModalCheckpoint   `json:"modal,omitempty"`
}

type ArchiveCheckpoint struct {
	StorageKey string `json:"storageKey"`
	SizeBytes  int64  `json:"sizeBytes"`
}

type ModalCheckpoint struct {
	ComputeProviderID string `json:"computeProviderId"`
	SnapshotID        string `json:"snapshotId"`
}

func (d CheckpointData) Strategy() CheckpointStrategy {
	switch {
	case d.Archive != nil:
		return CheckpointStrategyArchive
	case d.Modal != nil:
		return CheckpointStrategySnapshot
	default:
		return CheckpointStrategyNone
	}
}

func (d CheckpointData) Valid() bool {
	switch {
	case d.Archive != nil:
		return d.Modal == nil && d.Archive.StorageKey != "" && d.Archive.SizeBytes >= 0
	case d.Modal != nil:
		return d.Modal.ComputeProviderID != "" && d.Modal.SnapshotID != ""
	default:
		return false
	}
}

func CheckpointStorageKey(organisationID string, runID string, computeInstanceID string) string {
	return path.Join(
		organisationID,
		"checkpoints",
		runID,
		computeInstanceID+".tar.gz",
	)
}
