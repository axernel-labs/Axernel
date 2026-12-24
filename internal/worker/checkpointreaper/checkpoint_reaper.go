package checkpointreaper

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/storage"
	"github.com/axernel-labs/axernel/pkg/worker"
)

const (
	CheckpointReaperName      = "checkpoint-reaper"
	PeriodicReconcileInterval = 30 * time.Minute
)

type CheckpointReaperOperand struct {
	SessionID string
}

type CheckpointReaperSpec struct {
	SessionStore    stores.SessionStore
	ProjectStore    stores.ProjectStore
	CheckpointStore stores.RunCheckpointStore
	StorageBackend  storage.StorageBackend
}

type CheckpointReaper struct {
	worker.BaseWorker
	sessionsStore   stores.SessionStore
	projectsStore   stores.ProjectStore
	checkpointStore stores.RunCheckpointStore
	storageBackend  storage.StorageBackend
}

var _ worker.Worker = (*CheckpointReaper)(nil)
var _ worker.PeriodicReconcilable = (*CheckpointReaper)(nil)

func NewCheckpointReaper(spec CheckpointReaperSpec) *CheckpointReaper {
	return &CheckpointReaper{
		BaseWorker:      worker.NewBaseWorker(CheckpointReaperName),
		sessionsStore:   spec.SessionStore,
		projectsStore:   spec.ProjectStore,
		checkpointStore: spec.CheckpointStore,
		storageBackend:  spec.StorageBackend,
	}
}

func (w *CheckpointReaper) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *CheckpointReaper) GetInput(ctx context.Context) ([]worker.Operand, error) {
	sessionIDs, err := w.checkpointStore.ListSessionIDsPendingDeletion(ctx)
	if err != nil {
		return nil, err
	}

	operands := make([]worker.Operand, 0, len(sessionIDs))
	for _, sessionID := range sessionIDs {
		operands = append(operands, CheckpointReaperOperand{SessionID: sessionID})
	}
	return operands, nil
}

func (w *CheckpointReaper) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	sessionID := operand.(CheckpointReaperOperand).SessionID
	session, err := w.sessionsStore.Get(ctx, sessionID)
	if err != nil {
		return worker.Result{}, err
	}

	project, err := w.projectsStore.Get(ctx, session.ProjectID)
	if err != nil {
		return worker.Result{}, err
	}

	keep := *project.CheckpointRetentionCount
	if keep == 0 {
		return worker.Result{}, nil
	}

	checkpoints, err := w.checkpointStore.ListForDeletion(ctx, session.ID, keep)
	if err != nil {
		return worker.Result{}, err
	}

	latest := session.Status.LatestCheckpointRunID
	var deletionErr error
	for _, checkpoint := range checkpoints {
		if latest != nil && checkpoint.RunID == *latest {
			continue
		}
		if err := ctx.Err(); err != nil {
			return worker.Result{}, errors.Join(deletionErr, err)
		}
		if err := w.deleteCheckpoint(ctx, checkpoint); err != nil {
			deletionErr = errors.Join(deletionErr, err)
		}
	}
	return worker.Result{}, deletionErr
}

func (w *CheckpointReaper) deleteCheckpoint(ctx context.Context, checkpoint models.RunCheckpoint) error {
	err := w.storageBackend.Delete(ctx, checkpoint.StorageKey)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return fmt.Errorf("delete checkpoint archive for run %s: %w", checkpoint.RunID, err)
	}
	return w.checkpointStore.Delete(ctx, checkpoint.RunID)
}
