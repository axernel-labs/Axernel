package run

import (
	"context"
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

type RunComputeState struct {
	Ready    bool
	Instance *models.ComputeInstance
	Result   worker.Result
}

type ComputeReplacementReason string

const (
	ComputeReplacementDeleting             ComputeReplacementReason = "Deleting"
	ComputeReplacementLost                 ComputeReplacementReason = "Lost"
	ComputeReplacementStopped              ComputeReplacementReason = "Stopped"
	ComputeReplacementInsufficientLifetime ComputeReplacementReason = "InsufficientLifetime"
)

type ComputeInstanceClaimer interface {
	InternalClaimForRun(ctx context.Context, instanceID string, runID string) error
}

type ComputeProvider interface {
	Inspect(ctx context.Context, instance *models.ComputeInstance) (compute.Instance, error)
}

type ComputeAllocationReconciler interface {
	ReconcileAllocation(ctx context.Context, run *models.Run, session *models.Session) (RunComputeState, error)
	ReconcileMissingInstance(
		ctx context.Context,
		run *models.Run,
		session *models.Session,
		instanceID string,
	) (RunComputeState, error)
	ReconcileReplacement(
		ctx context.Context,
		run *models.Run,
		session *models.Session,
		instance *models.ComputeInstance,
		reason ComputeReplacementReason,
	) (RunComputeState, error)
}

type RunStatusRecorder interface {
	InternalRecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error
	InternalRecordExecutionCompleted(ctx context.Context, runID string, submission models.RunSubmission) error
	InternalRecordComputeInstance(ctx context.Context, runID string, computeInstanceID string) error
	InternalRecordComputeCondition(
		ctx context.Context,
		runID string,
		condition metav1.Condition,
	) (changed bool, err error)
	InternalRecordFailure(ctx context.Context, runID string, failure models.RunFailure) (changed bool, err error)
}

type SupervisorPreparation interface {
	EnsureReady(ctx context.Context, instance *models.ComputeInstance) (bool, error)
}

type SupervisorClient interface {
	GetRun(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
	) (run *supervisor.Run, found bool, err error)
}

type RunAssignmentReconciler interface {
	ReconcileAssignment(
		ctx context.Context,
		run *models.Run,
		session *models.Session,
		instance *models.ComputeInstance,
	) (worker.Result, error)
	ResupplyCredentials(
		ctx context.Context,
		run *models.Run,
		supervisorRun *supervisor.Run,
	) (worker.Result, error)
}

type RunCompletionReconciler interface {
	ReconcileCompletion(
		ctx context.Context,
		run *models.Run,
		supervisorRun *supervisor.Run,
	) (worker.Result, error)
}

type RunFailureCleanupReconciler interface {
	ReconcileFailureCleanup(ctx context.Context, run *models.Run) (worker.Result, error)
}
