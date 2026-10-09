// Package stream replays and follows ordered records from a caller-provided source.
package stream

import (
	"context"
	"time"
)

type Record[T any] struct {
	Cursor int64
	Value  T
}

type Source[T any] interface {
	ReadAfter(ctx context.Context, after int64, limit int) ([]Record[T], error)
	Completed(ctx context.Context) (bool, error)
}

type StreamerSpec[T any] struct {
	Source       Source[T]
	BatchSize    int
	PollInterval time.Duration
}
