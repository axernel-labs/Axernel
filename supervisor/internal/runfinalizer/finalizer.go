package runfinalizer

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type RunStatusRecorder interface {
	RecordCompleted(ctx context.Context, runID string, runAttempt int) error
	RecordFailed(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	RecordInterrupted(ctx context.Context, runID string, runAttempt int, reason string) error
}

type FinalizerSpec struct {
	Events      stores.RunEventStore
	Submissions stores.RunSubmissionStore
	Status      RunStatusRecorder
}

type finalizer struct {
	events      stores.RunEventStore
	submissions stores.RunSubmissionStore
	status      RunStatusRecorder
}

func NewFinalizer(spec FinalizerSpec) *finalizer {
	return &finalizer{events: spec.Events, submissions: spec.Submissions, status: spec.Status}
}

func (f *finalizer) Finalize(ctx context.Context, run models.Run, process runnerprocess.ProcessObservation) error {
	if run.Status.IsConditionTrue(models.RunFailedCondition) && run.Status.Failure != nil {
		return f.status.RecordFailed(ctx, run.ID, run.Status.RunAttempt, *run.Status.Failure)
	}
	event, err := f.events.ExecutionFinishedEvent(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return fmt.Errorf("read final event for run %s: %w", run.ID, err)
	}
	decision := decide(event, process)
	switch decision.Kind {
	case decisionFailed:
		return f.status.RecordFailed(ctx, run.ID, run.Status.RunAttempt, *decision.Failure)
	case decisionInterrupted:
		return f.status.RecordInterrupted(ctx, run.ID, run.Status.RunAttempt, decision.Reason)
	case decisionVerifyAcceptedSubmission:
		return f.finalizeAcceptedSubmission(ctx, run)
	default:
		return fmt.Errorf("unsupported finalization decision %q", decision.Kind)
	}
}

func (f *finalizer) finalizeAcceptedSubmission(ctx context.Context, run models.Run) error {
	saved, err := f.submissions.Get(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return fmt.Errorf("read accepted submission for run %s: %w", run.ID, err)
	}
	if saved == nil {
		return f.status.RecordFailed(ctx, run.ID, run.Status.RunAttempt, models.RunFailure{
			Code:    models.RunFailureRunnerProtocol,
			Message: "Runner reported success without an accepted submission.",
		})
	}
	return f.status.RecordCompleted(ctx, run.ID, run.Status.RunAttempt)
}
