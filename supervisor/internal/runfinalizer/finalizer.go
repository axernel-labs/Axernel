package runfinalizer

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type RunStatusRecorder interface {
	RecordCheckpointNotReady(ctx context.Context, runID string, runAttempt int, reason, message string) error
	// RecordProcessingCompleted adds Completed while preserving the existing outcome.
	RecordProcessingCompleted(ctx context.Context, runID string, runAttempt int) error
	// RecordCompletedWithFailure adds Failed and Completed with the failure details.
	RecordCompletedWithFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error
	// RecordCompletedWithInterruption adds Interrupted and Completed with the interruption reason.
	RecordCompletedWithInterruption(ctx context.Context, runID string, runAttempt int, reason string) error
}

type FinalizerSpec struct {
	Events      stores.RunEventStore
	Submissions stores.RunSubmissionStore
	Status      RunStatusRecorder
	Logger      logger.Logger
}

type finalizer struct {
	events      stores.RunEventStore
	submissions stores.RunSubmissionStore
	status      RunStatusRecorder
	logger      logger.Logger
}

func NewFinalizer(spec FinalizerSpec) *finalizer {
	return &finalizer{events: spec.Events, submissions: spec.Submissions, status: spec.Status, logger: spec.Logger}
}

func (f *finalizer) Finalize(ctx context.Context, run models.Run, process runnerprocess.ProcessObservation) (retry bool, err error) {
	if run.Status.IsConditionTrue(models.RunFailedCondition) {
		return false, f.status.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
	}
	executionFinishedEvent, err := f.events.ExecutionFinishedEvent(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return false, fmt.Errorf("read final event for run %s: %w", run.ID, err)
	}
	decision := decide(executionFinishedEvent, process)
	switch decision.Kind {
	case decisionFailed:
		return false, f.status.RecordCompletedWithFailure(ctx, run.ID, run.Status.RunAttempt, *decision.Failure)
	case decisionInterrupted:
		return false, f.status.RecordCompletedWithInterruption(ctx, run.ID, run.Status.RunAttempt, decision.Reason)
	case decisionVerifyAcceptedSubmission:
		return f.finalizeAcceptedSubmission(ctx, run, executionFinishedEvent)
	default:
		return false, fmt.Errorf("unsupported finalization decision %q", decision.Kind)
	}
}

func (f *finalizer) finalizeAcceptedSubmission(
	ctx context.Context, run models.Run, executionFinishedEvent *models.RunnerExecutionFinishedEvent) (retry bool, err error) {
	acceptedSubmission, err := f.submissions.Get(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return false, fmt.Errorf("read accepted submission for run %s: %w", run.ID, err)
	}

	switch {
	case acceptedSubmission == nil && executionFinishedEvent == nil:
		f.logger.WithField("run_id", run.ID).Warn(ctx, "runner exited without a final event or accepted submission; retry requested")
		return true, nil
	// No accepted submission, but a final event. This is an error scenario.
	case acceptedSubmission == nil:
		return false, f.status.RecordCompletedWithFailure(ctx, run.ID, run.Status.RunAttempt, models.RunFailure{
			Code:    models.RunFailureRunnerProtocol,
			Message: "Runner reported success without an accepted submission.",
		})
	default:
		return false, f.completeAcceptedRun(ctx, run)
	}
}

func (f *finalizer) completeAcceptedRun(ctx context.Context, run models.Run) error {
	if !run.Spec.CheckpointEnabled {
		return f.status.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
	}
	if run.Status.IsConditionTrue(models.RunCheckpointReadyCondition) {
		return f.status.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
	}
	condition := models.FindStatusCondition(run.Status.Conditions, models.RunCheckpointReadyCondition)
	if condition != nil && condition.ObservedRunAttempt == run.Status.RunAttempt {
		return nil
	}
	return f.status.RecordCheckpointNotReady(ctx, run.ID, run.Status.RunAttempt,
		models.RunCheckpointPendingReason, "Accepted outcome is ready for checkpoint capture.")
}
