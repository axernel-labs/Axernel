package stream

import (
	"context"
	"errors"
	"time"
)

type Streamer[T any] struct {
	source       Source[T]
	batchSize    int
	pollInterval time.Duration
}

func NewStreamer[T any](spec StreamerSpec[T]) *Streamer[T] {
	return &Streamer[T]{
		source:       spec.Source,
		batchSize:    spec.BatchSize,
		pollInterval: spec.PollInterval,
	}
}

func (s *Streamer[T]) Stream(ctx context.Context, after int64, send func(Record[T]) error) error {
	if s.batchSize <= 0 || s.pollInterval <= 0 {
		return errors.New("stream batch size and poll interval must be positive")
	}
	completed := false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		records, err := s.source.ReadAfter(ctx, after, s.batchSize)
		if err != nil {
			return err
		}
		for _, record := range records {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := send(record); err != nil {
				return err
			}
			after = record.Cursor
		}
		if len(records) > 0 {
			continue
		}
		if completed {
			return nil
		}
		completed, err = s.source.Completed(ctx)
		if err != nil {
			return err
		}
		if completed {
			continue
		}
		if err := waitForPoll(ctx, s.pollInterval); err != nil {
			return err
		}
	}
}

func waitForPoll(ctx context.Context, interval time.Duration) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
