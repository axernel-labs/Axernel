package compute

import (
	"context"
	"errors"
)

var ErrSnapshotNotFound = errors.New("compute snapshot not found")

type Snapshot struct {
	Modal *ModalSnapshot
}

type ModalSnapshot struct {
	SnapshotID string
}

type SnapshotProvider interface {
	CreateSnapshot(ctx context.Context, reference InstanceReference) (*Snapshot, error)
	DeleteSnapshot(ctx context.Context, snapshot *Snapshot) error
}
