package stream

import (
	"context"
	"errors"
	"iter"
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

func (s *Streamer[T]) Stream(ctx context.Context, after int64) iter.Seq2[Record[T], error] {
	return func(yield func(Record[T], error) bool) {
		var zero Record[T]
		if s.batchSize <= 0 || s.pollInterval <= 0 {
			yield(zero, errors.New("stream batch size and poll interval must be positive"))
			return
		}

		cursor := after
		completed := false
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			records, err := s.source.ReadAfter(ctx, cursor, s.batchSize)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, record := range records {
				if err := ctx.Err(); err != nil {
					yield(zero, err)
					return
				}
				if !yield(record, nil) {
					return
				}
				cursor = record.Cursor
			}
			if len(records) > 0 {
				continue
			}
			if completed {
				return
			}
			completed, err = s.source.Completed(ctx)
			if err != nil {
				yield(zero, err)
				return
			}
			if completed {
				continue
			}
			if err := waitForPoll(ctx, s.pollInterval); err != nil {
				yield(zero, err)
				return
			}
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
