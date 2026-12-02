package run

import (
	"context"
	"io"
	"time"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RunOperand struct {
	ID string
}

type ModelGateway interface {
	InternalRevokeRunVirtualKey(ctx context.Context, runID string) error
}

type RunUsage interface {
	InternalRequestRunUsageRecording(ctx context.Context, runID string) error
}

type MCPAccess interface {
	InternalDeleteRunHeaderCredentials(ctx context.Context, runID string) error
	InternalRevokeRunAccess(ctx context.Context, runID string) error
}

type subReconciler interface {
	Name() string
	Reconcile(
		ctx context.Context,
		run *models.Run,
		session *models.Session,
	) (subReconcilerResult, error)
}

type subReconcilerResult struct {
	Stop            bool
	Requeue         bool
	RequeueAfter    time.Duration
	DeferredRequeue bool
}

func (r subReconcilerResult) stopsChain() bool {
	switch {
	case r.Stop:
		return true
	case r.DeferredRequeue:
		return false
	case r.Requeue:
		return true
	case r.RequeueAfter > 0:
		return true
	default:
		return false
	}
}

func mergeRequeue(scheduled worker.Result, result subReconcilerResult) worker.Result {
	if scheduled.Requeue || result.Requeue {
		return worker.Result{Requeue: true}
	}

	if result.RequeueAfter > 0 &&
		(scheduled.RequeueAfter == 0 || result.RequeueAfter < scheduled.RequeueAfter) {
		scheduled.RequeueAfter = result.RequeueAfter
	}

	return scheduled
}

type ComputeInstanceStartup struct {
	Mode              models.ComputeInstanceStartupMode
	CheckpointRestore *models.CheckpointRestoreSpec
}

type ComputeReplacementReason string

const (
	ComputeReplacementDeleting             ComputeReplacementReason = "Deleting"
	ComputeReplacementLost                 ComputeReplacementReason = "Lost"
	ComputeReplacementStopped              ComputeReplacementReason = "Stopped"
	ComputeReplacementInsufficientLifetime ComputeReplacementReason = "InsufficientLifetime"
)

type CreateComputeInstanceInput struct {
	SessionID         string
	StartupMode       models.ComputeInstanceStartupMode
	CheckpointRestore *models.CheckpointRestoreSpec
}

type ComputeInstanceService interface {
	CreateAndAssociateWithSession(
		ctx context.Context,
		input CreateComputeInstanceInput,
	) (*models.ComputeInstance, error)
	CreateReplacementAndAssociateWithSession(
		ctx context.Context,
		expectedInstanceID string,
		input CreateComputeInstanceInput,
	) (*models.ComputeInstance, error)
	InternalRequestDeletion(ctx context.Context, instanceID string, runID string) error
	InternalReleaseFromRun(ctx context.Context, instanceID string, runID string) error
	InternalClaimForRun(ctx context.Context, instanceID string, runID string) error
}

type ComputeProvider interface {
	SupervisorComputeProvider
	Inspect(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
}

type RunStatusRecorder interface {
	InternalRecordCancelled(ctx context.Context, runID string) (*models.Run, error)
	InternalRecordCompleted(ctx context.Context, run *models.Run) (bool, error)
	InternalRecordCheckpointPublished(ctx context.Context, runID string, checkpoint models.RunCheckpoint) error
	InternalRecordArtifactsPublished(ctx context.Context, runID string, artifacts []models.RunArtifact) error
	InternalRecordExecutionStarted(ctx context.Context, runID string, executionStartedAt time.Time) error
	InternalRecordExecutionCompleted(
		ctx context.Context,
		runID string,
		submission models.RunSubmission,
		executionCompletedAt time.Time,
	) error
	InternalRecordComputeInstance(ctx context.Context, runID string, computeInstanceID string) error
	InternalRecordComputeCondition(
		ctx context.Context,
		runID string,
		condition metav1.Condition,
	) (changed bool, err error)
	InternalRecordFailure(ctx context.Context, runID string, failure models.RunFailure) (changed bool, err error)
}

type SupervisorClient interface {
	CancelRun(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
	) (run *supervisor.Run, found bool, err error)
	OpenCheckpoint(ctx context.Context, instance *models.ComputeInstance, runID string) (io.ReadCloser, error)
	CheckReady(ctx context.Context, instance *models.ComputeInstance) error
	GetRun(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
	) (run *supervisor.Run, found bool, err error)
}

type SupervisorRunAssigner interface {
	Assign(
		ctx context.Context,
		run *models.Run,
		session *models.Session,
		instance *models.ComputeInstance,
	) error
	ResupplyCredentials(
		ctx context.Context,
		run *models.Run,
		instance *models.ComputeInstance,
		supervisorRun *supervisor.Run,
	) error
}

type SupervisorComputeProvider interface {
	Upload(ctx context.Context, instance *models.ComputeInstance, file compute.UploadFile) error
	Execute(ctx context.Context, instance *models.ComputeInstance, command compute.Command) (compute.CommandResult, error)
}

type CheckpointRestoreStatusRecorder interface {
	InternalRecordCheckpointRestored(ctx context.Context, instanceID string, checkpointRunID string) error
}

type PublishArtifactInput struct {
	RunID                       string
	ComputeInstanceID           string
	Name                        string
	SourcePathInComputeInstance string
	MediaType                   string
}

type ArtifactPublisher interface {
	InternalPublish(ctx context.Context, input PublishArtifactInput) (*models.Artifact, error)
}

type SessionStatusRecorder interface {
	InternalRecordRunnerSessionID(ctx context.Context, sessionID string, runnerSessionID string) error
	InternalRecordLatestCheckpoint(ctx context.Context, sessionID string, checkpointRunID string) error
}
