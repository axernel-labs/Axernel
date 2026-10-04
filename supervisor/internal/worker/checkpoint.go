package runworker

import (
	"context"
	"errors"

	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

func (w *RunWorker) reconcileCheckpoint(ctx context.Context, run models.Run) (worker.Result, error) {
	if run.Status.IsConditionTrue(models.RunCheckpointReadyCondition) {
		return worker.Result{}, w.service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
	}

	if err := w.service.RecordCheckpointNotReady(ctx, run.ID, run.Status.RunAttempt,
		models.RunCheckpointCapturingReason, "Capturing workspace and session state."); err != nil {
		return worker.Result{}, err
	}
	checkpoint, err := w.checkpointer.Capture(ctx, run.ID)
	if err != nil {
		return worker.Result{}, w.recordCheckpointCaptureFailure(ctx, run, err)
	}
	if err := w.service.RecordCheckpointReady(ctx, run.ID, run.Status.RunAttempt, checkpoint); err != nil {
		return worker.Result{}, err
	}
	return worker.Result{}, w.service.RecordProcessingCompleted(ctx, run.ID, run.Status.RunAttempt)
}

func (w *RunWorker) recordCheckpointCaptureFailure(ctx context.Context, run models.Run, captureErr error) error {
	statusErr := w.service.RecordCheckpointNotReady(ctx, run.ID, run.Status.RunAttempt,
		models.RunCheckpointCaptureFailedReason, captureErr.Error())
	return errors.Join(captureErr, statusErr)
}
