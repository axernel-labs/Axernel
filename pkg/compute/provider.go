package compute

import (
	"context"
	"time"
)

type Provider interface {
	Create(ctx context.Context, request CreateRequest) (Instance, error)
	Inspect(ctx context.Context, reference InstanceReference) (Instance, error)
	Delete(ctx context.Context, reference InstanceReference) error
}

type RestoreConfig struct {
	Modal *ModalRestoreConfig
}

type ModalRestoreConfig struct {
	SnapshotID string
}

type CreateRequest struct {
	InstanceID    string
	Image         string
	CPU           int32
	MemoryMiB     int32
	Environment   map[string]string
	Command       []string
	Ports         []int
	MaxLifetime   time.Duration
	RestoreConfig *RestoreConfig
}

type InstanceReference struct {
	InstanceID         string
	ProviderResourceID string
}

type Instance struct {
	ProviderResourceID string
	State              InstanceState
}

type InstanceState string

const (
	InstanceAbsent   InstanceState = "absent"
	InstanceStarting InstanceState = "starting"
	InstanceRunning  InstanceState = "running"
	InstanceStopped  InstanceState = "stopped"
)
