package run

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"k8s.io/apimachinery/pkg/api/meta"
)

type completionReconciler struct {
	runsStore        stores.RunStore
	sessionsStore    stores.SessionStore
	computeInstances ComputeInstanceService
	statusRecorder   RunStatusRecorder
	gatewayEnabled   bool
	modelGateway     ModelGateway
	mcpAccess        MCPAccess
}

func newCompletionReconciler(spec RunWorkerSpec) *completionReconciler {
	return &completionReconciler{
		runsStore:        spec.RunsStore,
		sessionsStore:    spec.SessionsStore,
		computeInstances: spec.ComputeInstances,
		statusRecorder:   spec.StatusRecorder,
		gatewayEnabled:   spec.GatewayEnabled,
		modelGateway:     spec.ModelGateway,
		mcpAccess:        spec.MCPAccess,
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

	if meta.IsStatusConditionTrue(current.Status.Conditions, models.RunCompletedCondition) {
		return subReconcilerResult{}, nil
	}
	if meta.IsStatusConditionTrue(current.Status.Conditions, models.RunFailedCondition) {
		return subReconcilerResult{Requeue: true}, nil
	}

	session, err := r.sessionsStore.Get(ctx, current.SessionID)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !runReadyForCompletion(current, session) {
		return subReconcilerResult{Requeue: true}, nil
	}

	if r.gatewayEnabled {
		if err := r.modelGateway.InternalRevokeRunVirtualKey(ctx, current.ID); err != nil {
			return subReconcilerResult{}, err
		}
		if err := r.mcpAccess.InternalRevokeRunAccess(ctx, current.ID); err != nil {
			return subReconcilerResult{}, err
		}
	}

	if err := r.mcpAccess.InternalDeleteRunHeaderCredentials(ctx, current.ID); err != nil {
		return subReconcilerResult{}, err
	}

	if err := r.computeInstances.InternalReleaseFromRun(ctx, *current.Status.ComputeInstanceID, current.ID); err != nil {
		return subReconcilerResult{}, err
	}

	return subReconcilerResult{}, r.statusRecorder.InternalRecordCompleted(ctx, current.ID)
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
