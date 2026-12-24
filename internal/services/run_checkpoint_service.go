package services

import (
	"context"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	runworker "github.com/axernel-labs/axernel/internal/worker/run"
)

type RunCheckpointServiceSpec struct {
	RunCheckpointStore   stores.RunCheckpointStore
	RunStore             stores.RunStore
	SessionStore         stores.SessionStore
	ComputeInstanceStore stores.ComputeInstanceStore
	AtomicExecutor       stores.AtomicExecutor
}

type runCheckpointService struct {
	checkpointStore stores.RunCheckpointStore
	runsStore       stores.RunStore
	sessionsStore   stores.SessionStore
	instancesStore  stores.ComputeInstanceStore
	atomicExecutor  stores.AtomicExecutor
}

func NewRunCheckpointService(spec RunCheckpointServiceSpec) runworker.RunCheckpointService {
	return &runCheckpointService{
		checkpointStore: spec.RunCheckpointStore,
		runsStore:       spec.RunStore,
		sessionsStore:   spec.SessionStore,
		instancesStore:  spec.ComputeInstanceStore,
		atomicExecutor:  spec.AtomicExecutor,
	}
}

func (s *runCheckpointService) InternalRecordPublication(
	ctx context.Context,
	runID string,
	input runworker.PublishedCheckpoint,
) error {
	if input.StorageKey == "" || input.RunnerSessionID == "" || input.SizeBytes < 0 {
		return apperrors.InvalidRequest("Checkpoint is missing valid recovery metadata.")
	}
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessionsStore.GetForUpdate(txCtx, input.SessionID)
		if err != nil {
			return err
		}
		run, err := s.runsStore.GetForUpdate(txCtx, runID)
		if err != nil {
			return err
		}
		if run.SessionID != session.ID {
			return apperrors.InvalidRequest("Checkpoint run must belong to the session.")
		}
		if run.Status.IsCompleted() || run.Status.IsCheckpointPublished() {
			return nil
		}

		checkpoint := &models.RunCheckpoint{
			RunID:           run.ID,
			SessionID:       run.SessionID,
			StorageKey:      input.StorageKey,
			RunnerSessionID: input.RunnerSessionID,
			SizeBytes:       input.SizeBytes,
		}
		if err := s.checkpointStore.Create(txCtx, checkpoint); err != nil {
			return err
		}

		run.Status.MarkCheckpointPublished()
		if err := s.runsStore.UpdateStatus(txCtx, run.ID, run.Status); err != nil {
			return err
		}
		return s.sessionsStore.UpdateLatestCheckpointRunID(txCtx, session.ID, run.ID)
	})
}

func (s *runCheckpointService) InternalRecordRestoration(
	ctx context.Context,
	instanceID string,
	checkpointRunID string,
) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		checkpoint, err := s.checkpointStore.Get(txCtx, checkpointRunID)
		if err != nil {
			return err
		}

		session, err := s.sessionsStore.GetForUpdate(txCtx, checkpoint.SessionID)
		if err != nil {
			return err
		}

		// The sandbox may have been replaced during restore.
		current := session.Status.CurrentComputeInstanceID
		if current == nil || *current != instanceID {
			return apperrors.SessionComputeInstanceMismatch(session.ID)
		}

		instance, err := s.instancesStore.GetForUpdate(txCtx, instanceID)
		if err != nil {
			return err
		}
		if instance.Status.IsCheckpointRestored(checkpointRunID) {
			return nil
		}

		instance.Status.MarkCheckpointRestored(checkpointRunID)
		if err := s.instancesStore.UpdateStatus(txCtx, instance.ID, instance.Status); err != nil {
			return err
		}
		return s.sessionsStore.UpdateRunnerSessionID(txCtx, session.ID, checkpoint.RunnerSessionID)
	})
}
