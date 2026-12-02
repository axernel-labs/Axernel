package run

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

const (
	RunWorkerName                  = "runs"
	PeriodicReconcileInterval      = 15 * time.Minute
	SupervisorPreparationAllowance = 30 * time.Second
	defaultRequeueAfter            = 10 * time.Second
)

type RunWorkerSpec struct {
	SessionsStore            stores.SessionStore
	OrganisationResolver     auth.OrganisationResolver
	SessionStatusRecorder    SessionStatusRecorder
	ArtifactPublisher        ArtifactPublisher
	RunsStore                stores.RunStore
	ProvidersStore           stores.ComputeProviderStore
	InstancesStore           stores.ComputeInstanceStore
	ComputeInstances         ComputeInstanceService
	ComputeProvider          ComputeProvider
	StatusRecorder           RunStatusRecorder
	StorageBackend           storage.StorageBackend
	CheckpointStatusRecorder CheckpointRestoreStatusRecorder
	Supervisor               SupervisorClient
	Assigner                 SupervisorRunAssigner
	GatewayEnabled           bool
	ModelGateway             ModelGateway
	MCPAccess                MCPAccess
	RunUsage                 RunUsage
}

type RunWorker struct {
	worker.BaseWorker
	runsStore       stores.RunStore
	sessionsStore   stores.SessionStore
	subReconcilers  []subReconciler
	statusRecorder  RunStatusRecorder
	cleanup         *cleanupReconciler
	instancesStore  stores.ComputeInstanceStore
	computeProvider ComputeProvider
	supervisor      SupervisorClient
}

var _ worker.Worker = (*RunWorker)(nil)
var _ worker.PeriodicReconcilable = (*RunWorker)(nil)

func NewRunWorker(spec RunWorkerSpec) *RunWorker {
	base := worker.NewBaseWorker(RunWorkerName)
	computeReconciler := newComputeReconciler(spec, base.Logger())
	cleanup := newCleanupReconciler(spec)
	return &RunWorker{
		BaseWorker:      base,
		runsStore:       spec.RunsStore,
		sessionsStore:   spec.SessionsStore,
		statusRecorder:  spec.StatusRecorder,
		cleanup:         cleanup,
		instancesStore:  spec.InstancesStore,
		computeProvider: spec.ComputeProvider,
		supervisor:      spec.Supervisor,
		subReconcilers: []subReconciler{
			computeReconciler,
			newSupervisorPreparationReconciler(spec),
			newSupervisorExecutionReconciler(spec, computeReconciler),
			newPublicationReconciler(spec),
			newCompletionReconciler(spec, cleanup),
		},
	}
}

func (w *RunWorker) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	runID := operand.(RunOperand).ID

	run, err := w.runsStore.Get(ctx, runID)
	switch {
	case apperrors.IsNotFound(err):
		return worker.Result{}, nil
	case err != nil:
		return worker.Result{}, fmt.Errorf("load run %s: %w", runID, err)
	case run.Status.IsCompleted():
		return worker.Result{}, nil
	}

	session, err := w.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("load session %s for run %s: %w", run.SessionID, run.ID, err)
	}

	w.Logger().WithFields(map[string]any{
		"run_id":     run.ID,
		"session_id": session.ID,
		"phase":      run.Status.Phase,
	}).Debug(ctx, "reconciling run")

	return w.reconcileRun(ctx, run, session)
}

func (w *RunWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *RunWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	runIDs, err := w.runsStore.ListUnfinishedIDs(ctx)
	if err != nil {
		return nil, err
	}

	operands := make([]worker.Operand, len(runIDs))
	for index, runID := range runIDs {
		operands[index] = RunOperand{ID: runID}
	}

	return operands, nil
}

func (w *RunWorker) reconcileStages(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (worker.Result, error) {
	var scheduled worker.Result

	for _, reconciler := range w.subReconcilers {
		if err := ctx.Err(); err != nil {
			return worker.Result{}, err
		}

		result, err := reconciler.Reconcile(ctx, run, session)
		if err != nil {
			return worker.Result{}, fmt.Errorf(
				"reconcile %s for run %s: %w",
				reconciler.Name(),
				run.ID,
				err,
			)
		}

		scheduled = mergeRequeue(scheduled, result)
		if result.stopsChain() {
			return scheduled, nil
		}
	}

	return scheduled, nil
}

func (w *RunWorker) reconcileRun(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (worker.Result, error) {
	if ctx.Err() != nil {
		return worker.Result{}, ctx.Err()
	}

	if cancellationPending(run) {
		current, err := w.statusRecorder.InternalRecordCancelled(ctx, run.ID)
		if err != nil {
			return worker.Result{}, err
		}
		run = current
	}

	switch {
	case run.Status.IsCompleted():
		return worker.Result{}, nil
	case run.Status.IsFailed():
		return w.cleanup.ReconcileCleanup(ctx, run, session)
	case run.Status.IsCancelled():
		return w.reconcileCancelledRun(ctx, run, session)
	}

	if runReadyForCompletion(run, session) {
		return w.cleanup.ReconcileCleanup(ctx, run, session)
	}

	return w.reconcileActiveRun(ctx, run, session)
}

func cancellationPending(run *models.Run) bool {
	return run.CancellationRequestedAt != nil &&
		!run.Status.IsCompleted() &&
		!run.Status.IsFailed() &&
		!run.Status.IsCancelled()
}

func (w *RunWorker) reconcileActiveRun(ctx context.Context, run *models.Run, session *models.Session) (worker.Result, error) {
	result, err := w.reconcileStages(ctx, run, session)
	if err == nil {
		return result, nil
	}

	var terminal *apperrors.TerminalRunError
	if !errors.As(err, &terminal) {
		return worker.Result{}, err
	}

	failure := models.RunFailure{Code: terminal.Code, Message: terminal.Message}
	changed, recordErr := w.statusRecorder.InternalRecordFailure(ctx, run.ID, failure)
	if recordErr != nil {
		return worker.Result{}, recordErr
	}
	if changed {
		w.Logger().WithFields(map[string]any{
			"run_id":       run.ID,
			"failure_code": failure.Code,
			"cause":        terminal.Cause,
		}).Error(ctx, "%s", failure.Message)
	}
	return worker.Result{Requeue: true}, nil
}
