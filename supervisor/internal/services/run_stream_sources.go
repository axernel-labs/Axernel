package services

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/pkg/stream"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type runEventSource struct {
	runID  string
	runs   stores.RunStore
	events stores.RunEventStore
}

func (s *runEventSource) ReadAfter(
	ctx context.Context, after int64, limit int) ([]stream.Record[models.RunnerEventRecord], error) {
	rows, err := s.events.ListAfter(ctx, s.runID, after, limit)
	if err != nil {
		return nil, err
	}
	records := make([]stream.Record[models.RunnerEventRecord], 0, len(rows))
	for _, row := range rows {
		records = append(records, stream.Record[models.RunnerEventRecord]{Cursor: row.ID, Value: row.Record})
	}
	return records, nil
}

func (s *runEventSource) Completed(ctx context.Context) (bool, error) {
	run, err := s.runs.Get(ctx, s.runID)
	if err != nil {
		return false, err
	}
	return run.Status.IsConditionTrue(models.RunExecutionCompletedCondition) ||
		run.Status.IsConditionTrue(models.RunCompletedCondition), nil
}

type runAuditSource struct {
	runID string
	runs  stores.RunStore
	audit stores.RunAuditStore
}

func (s *runAuditSource) ReadAfter(
	ctx context.Context,
	after int64,
	limit int,
) ([]stream.Record[models.RunnerAuditRecord], error) {
	rows, err := s.audit.ListAfter(ctx, s.runID, after, limit)
	if err != nil {
		return nil, err
	}
	records := make([]stream.Record[models.RunnerAuditRecord], 0, len(rows))
	for _, row := range rows {
		records = append(records, stream.Record[models.RunnerAuditRecord]{Cursor: row.ID, Value: row.Record})
	}
	return records, nil
}

func (s *runAuditSource) Completed(ctx context.Context) (bool, error) {
	run, err := s.runs.Get(ctx, s.runID)
	if err != nil {
		return false, err
	}
	return run.Status.IsConditionTrue(models.RunExecutionCompletedCondition) ||
		run.Status.IsConditionTrue(models.RunCompletedCondition), nil
}
