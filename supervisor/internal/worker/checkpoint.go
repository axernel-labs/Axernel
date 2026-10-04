package runworker

import (
	"context"
	"errors"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

func (w *RunWorker) reconcileCheckpoint(ctx context.Context, run models.Run) error {
	if run.Status.IsConditionTrue(models.RunCheckpointReadyCondition) {
		return nil
	}

	if err := w.service.RecordCheckpointNotReady(ctx, run.ID, run.Status.RunAttempt,
		models.RunCheckpointCapturingReason, "Capturing workspace and session state."); err != nil {
		return err
	}
	checkpoint, err := w.checkpointer.Capture(ctx, run.ID)
	if err != nil {
		return w.recordCheckpointCaptureFailure(ctx, run, err)
	}
	return w.service.RecordCheckpointReady(ctx, run.ID, run.Status.RunAttempt, checkpoint)
}

func (w *RunWorker) recordCheckpointCaptureFailure(ctx context.Context, run models.Run, captureErr error) error {
	statusErr := w.service.RecordCheckpointNotReady(
		ctx,
		run.ID,
		run.Status.RunAttempt,
		models.RunCheckpointCaptureFailedReason,
		captureErr.Error(),
	)
	return errors.Join(captureErr, statusErr)
}
