package services

import (
	"context"
	"fmt"

	"github.com/axernel-labs/axernel/internal/checkpoints"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
)

type RunCheckpointService interface {
	Strategy(ctx context.Context, session *models.Session) (models.CheckpointStrategy, error)
	Publish(ctx context.Context, input checkpoints.PublishInput) (published bool, err error)
	GetRestoreStartupMode(
		ctx context.Context,
		sessionID string,
		checkpointRunID string,
	) (models.ComputeInstanceStartupMode, error)
	GetRestoreConfig(ctx context.Context, instance *models.ComputeInstance) (*compute.RestoreConfig, error)
	Restore(ctx context.Context, instance *models.ComputeInstance) error
	Delete(ctx context.Context, checkpoint *models.RunCheckpoint) error
}

type RunCheckpointServiceSpec struct {
	RunCheckpointStore   stores.RunCheckpointStore
	RunStore             stores.RunStore
	SessionStore         stores.SessionStore
	ComputeInstanceStore stores.ComputeInstanceStore
	ComputeProviderStore stores.ComputeProviderStore
	AtomicExecutor       stores.AtomicExecutor
	SupervisorService    SupervisorService
	ArchiveBackend       checkpoints.Backend
	SnapshotBackend      checkpoints.Backend
}

type runCheckpointService struct {
	checkpointStore   stores.RunCheckpointStore
	runsStore         stores.RunStore
	sessionsStore     stores.SessionStore
	instancesStore    stores.ComputeInstanceStore
	providersStore    stores.ComputeProviderStore
	atomicExecutor    stores.AtomicExecutor
	supervisorService SupervisorService
	archiveBackend    checkpoints.Backend
	snapshotBackend   checkpoints.Backend
}

func NewRunCheckpointService(spec RunCheckpointServiceSpec) RunCheckpointService {
	return &runCheckpointService{
		checkpointStore:   spec.RunCheckpointStore,
		runsStore:         spec.RunStore,
		sessionsStore:     spec.SessionStore,
		instancesStore:    spec.ComputeInstanceStore,
		providersStore:    spec.ComputeProviderStore,
		atomicExecutor:    spec.AtomicExecutor,
		supervisorService: spec.SupervisorService,
		archiveBackend:    spec.ArchiveBackend,
		snapshotBackend:   spec.SnapshotBackend,
	}
}

func (s *runCheckpointService) Strategy(
	ctx context.Context,
	session *models.Session,
) (models.CheckpointStrategy, error) {
	if !session.CheckpointEnabled {
		return models.CheckpointStrategyNone, nil
	}

	provider, err := s.providersStore.Get(ctx, session.ComputeProviderID)
	if err != nil {
		return "", err
	}

	switch provider.Type {
	case models.ComputeProviderModal:
		return models.CheckpointStrategySnapshot, nil
	default:
		return models.CheckpointStrategyArchive, nil
	}
}

func (s *runCheckpointService) Publish(
	ctx context.Context,
	input checkpoints.PublishInput,
) (bool, error) {
	strategy, err := s.Strategy(ctx, input.Session)
	if err != nil {
		return false, err
	}
	backend, err := s.backendFor(strategy)
	if err != nil {
		return false, err
	}

	instanceID := input.Run.Status.ComputeInstanceID
	if instanceID == nil {
		return false, fmt.Errorf("run %s has no compute instance for checkpoint publication", input.Run.ID)
	}
	instance, err := s.instancesStore.Get(ctx, *instanceID)
	if err != nil {
		return false, err
	}
	supervisorRun, found, err := s.supervisorService.GetRun(ctx, instance, input.Run.ID)
	if err != nil {
		return false, err
	}
	if !found {
		return false, apperrors.SupervisorProtocolFailure("Supervisor run is missing during checkpoint publication.")
	}
	runnerSessionID := supervisorRun.Status.GetSessionId()
	if runnerSessionID == "" {
		return false, apperrors.SupervisorProtocolFailure("Supervisor run is missing its runner session ID.")
	}

	data, captured, err := backend.Capture(ctx, checkpoints.CaptureInput{
		Run:           input.Run,
		Session:       input.Session,
		Instance:      instance,
		SupervisorRun: supervisorRun,
	})
	if err != nil {
		return false, err
	}
	if !captured {
		return false, nil
	}
	if data == nil || !data.Valid() {
		return false, apperrors.InvalidRequest("Checkpoint is missing valid recovery metadata.")
	}

	return s.recordPublication(ctx, &models.RunCheckpoint{
		RunID:           input.Run.ID,
		SessionID:       input.Session.ID,
		RunnerSessionID: runnerSessionID,
		Data:            *data,
	})
}

func (s *runCheckpointService) backendFor(strategy models.CheckpointStrategy) (checkpoints.Backend, error) {
	switch strategy {
	case models.CheckpointStrategyArchive:
		return s.archiveBackend, nil
	case models.CheckpointStrategySnapshot:
		return s.snapshotBackend, nil
	default:
		return nil, fmt.Errorf("unsupported checkpoint strategy %q", strategy)
	}
}

func (s *runCheckpointService) recordPublication(
	ctx context.Context,
	checkpoint *models.RunCheckpoint,
) (bool, error) {
	var published bool
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessionsStore.GetForUpdate(txCtx, checkpoint.SessionID)
		if err != nil {
			return err
		}
		run, err := s.runsStore.GetForUpdate(txCtx, checkpoint.RunID)
		if err != nil {
			return err
		}
		if run.SessionID != session.ID {
			return apperrors.InvalidRequest("Checkpoint run must belong to the session.")
		}
		if run.Status.IsCheckpointPublished() {
			published = true
			return nil
		}
		if run.Status.IsCompleted() || run.Status.IsFailed() || run.Status.IsCancelled() {
			return nil
		}

		if err := s.checkpointStore.Create(txCtx, checkpoint); err != nil {
			return err
		}
		run.Status.MarkCheckpointPublished()
		if err := s.runsStore.UpdateStatus(txCtx, run.ID, run.Status); err != nil {
			return err
		}
		if err := s.sessionsStore.UpdateLatestCheckpointRunID(txCtx, session.ID, run.ID); err != nil {
			return err
		}
		published = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return published, nil
}

func (s *runCheckpointService) GetRestoreStartupMode(
	ctx context.Context,
	sessionID string,
	checkpointRunID string,
) (models.ComputeInstanceStartupMode, error) {
	plan, err := s.getRestorePlan(ctx, sessionID, checkpointRunID)
	if err != nil {
		return "", err
	}
	return plan.StartupMode, nil
}

func (s *runCheckpointService) GetRestoreConfig(
	ctx context.Context,
	instance *models.ComputeInstance,
) (*compute.RestoreConfig, error) {
	restore := instance.Spec.CheckpointRestore
	if restore == nil {
		return nil, nil
	}

	plan, err := s.getRestorePlan(ctx, instance.Spec.SessionID, restore.CheckpointRunID)
	if err != nil {
		return nil, err
	}
	return plan.RestoreConfig, nil
}

func (s *runCheckpointService) getRestorePlan(
	ctx context.Context,
	sessionID string,
	checkpointRunID string,
) (*checkpoints.RestorePlan, error) {
	checkpoint, backend, err := s.resolveRestoreCheckpoint(ctx, sessionID, checkpointRunID)
	if err != nil {
		return nil, err
	}
	return backend.GetRestorePlan(checkpoint)
}

func (s *runCheckpointService) resolveRestoreCheckpoint(
	ctx context.Context,
	sessionID string,
	checkpointRunID string,
) (*models.RunCheckpoint, checkpoints.Backend, error) {
	checkpoint, err := s.checkpointStore.Get(ctx, checkpointRunID)
	if err != nil {
		return nil, nil, err
	}
	if checkpoint.SessionID != sessionID {
		return nil, nil, fmt.Errorf("checkpoint run %s does not belong to session %s", checkpoint.RunID, sessionID)
	}
	if checkpoint.DeletedAt != nil || !checkpoint.Data.Valid() {
		return nil, nil, apperrors.SessionStateUnavailable(sessionID)
	}

	backend, err := s.backendFor(checkpoint.Data.Strategy())
	if err != nil {
		return nil, nil, err
	}
	return checkpoint, backend, nil
}

func (s *runCheckpointService) Restore(ctx context.Context, instance *models.ComputeInstance) error {
	restore := instance.Spec.CheckpointRestore
	if restore == nil {
		return nil
	}

	checkpoint, backend, err := s.resolveRestoreCheckpoint(ctx, instance.Spec.SessionID, restore.CheckpointRunID)
	if err != nil {
		return err
	}
	if err := backend.Restore(ctx, instance, checkpoint); err != nil {
		return err
	}
	return s.recordRestoration(ctx, instance.ID, checkpoint.RunID)
}

func (s *runCheckpointService) recordRestoration(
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

func (s *runCheckpointService) Delete(ctx context.Context, checkpoint *models.RunCheckpoint) error {
	if checkpoint.DeletedAt != nil {
		return nil
	}
	if !checkpoint.Data.Valid() {
		return fmt.Errorf("invalid checkpoint data for run %s", checkpoint.RunID)
	}

	backend, err := s.backendFor(checkpoint.Data.Strategy())
	if err != nil {
		return err
	}
	if err := backend.Delete(ctx, checkpoint); err != nil {
		return fmt.Errorf("delete checkpoint for run %s: %w", checkpoint.RunID, err)
	}
	return s.checkpointStore.Delete(ctx, checkpoint.RunID)
}
