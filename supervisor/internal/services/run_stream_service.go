package services

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/stream"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

const (
	runStreamBatchSize    = 100
	runStreamPollInterval = 500 * time.Millisecond
)

type RunStreamService interface {
	StreamEvents(
		ctx context.Context,
		runID string,
		afterID int64,
		send func(stream.Record[models.RunnerEventRecord]) error,
	) error
	StreamAudit(
		ctx context.Context,
		runID string,
		afterID int64,
		send func(stream.Record[models.RunnerAuditRecord]) error,
	) error
}

type RunStreamServiceSpec struct {
	Runs   stores.RunStore
	Events stores.RunEventStore
	Audit  stores.RunAuditStore
}

type runStreamService struct {
	runs   stores.RunStore
	events stores.RunEventStore
	audit  stores.RunAuditStore
}

func NewRunStreamService(spec RunStreamServiceSpec) RunStreamService {
	return &runStreamService{runs: spec.Runs, events: spec.Events, audit: spec.Audit}
}

func (s *runStreamService) StreamEvents(
	ctx context.Context,
	runID string,
	afterID int64,
	send func(stream.Record[models.RunnerEventRecord]) error,
) error {
	source := &runEventSource{runID: runID, runs: s.runs, events: s.events}
	streamer := stream.NewStreamer(stream.StreamerSpec[models.RunnerEventRecord]{
		Source:       source,
		BatchSize:    runStreamBatchSize,
		PollInterval: runStreamPollInterval,
	})
	return streamer.Stream(ctx, afterID, send)
}

func (s *runStreamService) StreamAudit(
	ctx context.Context,
	runID string,
	afterID int64,
	send func(stream.Record[models.RunnerAuditRecord]) error,
) error {
	source := &runAuditSource{runID: runID, runs: s.runs, audit: s.audit}
	streamer := stream.NewStreamer(stream.StreamerSpec[models.RunnerAuditRecord]{
		Source:       source,
		BatchSize:    runStreamBatchSize,
		PollInterval: runStreamPollInterval,
	})
	return streamer.Stream(ctx, afterID, send)
}
