package run

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"k8s.io/apimachinery/pkg/api/meta"
)

type completionReconciler struct {
	runsStore     stores.RunStore
	sessionsStore stores.SessionStore
	cleanup       *cleanupReconciler
}

func newCompletionReconciler(spec RunWorkerSpec, cleanup *cleanupReconciler) *completionReconciler {
	return &completionReconciler{
		runsStore:     spec.RunsStore,
		sessionsStore: spec.SessionsStore,
		cleanup:       cleanup,
	}
}

func (r *completionReconciler) Name() string {
	return "completion-reconciler"
}

func (r *completionReconciler) Reconcile(
	ctx context.Context,
	run *models.Run,
	_ *models.Session,
) (subReconcilerResult, error) {
	current, err := r.runsStore.Get(ctx, run.ID)
	if err != nil {
		return subReconcilerResult{}, err
	}

	if current.Status.IsCompleted() {
		return subReconcilerResult{}, nil
	}
	if current.Status.IsFailed() || current.Status.IsCancelled() {
		return subReconcilerResult{Requeue: true}, nil
	}

	session, err := r.sessionsStore.Get(ctx, current.SessionID)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !runReadyForCompletion(current, session) {
		return subReconcilerResult{Requeue: true}, nil
	}

	result, err := r.cleanup.ReconcileCleanup(ctx, current, session)
	return subReconcilerResult{
		Stop:         true,
		Requeue:      result.Requeue,
		RequeueAfter: result.RequeueAfter,
	}, err
}

func runReadyForCompletion(run *models.Run, session *models.Session) bool {
	return executionAndArtifactsCompleted(run) && checkpointPublicationCompleted(run, session)
}

func executionAndArtifactsCompleted(run *models.Run) bool {
	conditions := run.Status.Conditions
	return meta.IsStatusConditionTrue(conditions, models.RunExecutionCompletedCondition) &&
		meta.IsStatusConditionTrue(conditions, models.RunArtifactsPublishedCondition)
}

func checkpointPublicationCompleted(run *models.Run, session *models.Session) bool {
	if !session.CheckpointEnabled {
		return true
	}
	if !meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCheckpointPublishedCondition) {
		return false
	}
	return sessionReferencesCheckpoint(session, run.ID)
}

func sessionReferencesCheckpoint(session *models.Session, runID string) bool {
	checkpointRunID := session.Status.LatestCheckpointRunID
	return checkpointRunID != nil && *checkpointRunID == runID
}
