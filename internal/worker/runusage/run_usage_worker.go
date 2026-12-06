package runusage

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

const (
	RunUsageWorkerName        = "run-usage"
	PeriodicReconcileInterval = 5 * time.Minute
	GatewayLogSettlePeriod    = 15 * time.Second
)

type RunUsageOperand struct {
	ID string
}

type RunUsageStore interface {
	ListPendingRunIDsForCompletedRuns(ctx context.Context) ([]string, error)
}

type RunsStore interface {
	Get(ctx context.Context, runID string) (*models.Run, error)
}

type RunUsageRecorder interface {
	InternalRecordRunUsage(ctx context.Context, runID string) (done bool, err error)
}

type RunUsageWorkerSpec struct {
	RunUsageStore RunUsageStore
	RunsStore     RunsStore
	Recorder      RunUsageRecorder
}

type RunUsageWorker struct {
	worker.BaseWorker

	runUsageStore RunUsageStore
	runsStore     RunsStore
	recorder      RunUsageRecorder
}

var _ worker.Worker = (*RunUsageWorker)(nil)
var _ worker.PeriodicReconcilable = (*RunUsageWorker)(nil)

func NewRunUsageWorker(spec RunUsageWorkerSpec) *RunUsageWorker {
	return &RunUsageWorker{
		BaseWorker:    worker.NewBaseWorker(RunUsageWorkerName),
		runUsageStore: spec.RunUsageStore,
		runsStore:     spec.RunsStore,
		recorder:      spec.Recorder,
	}
}

func (w *RunUsageWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *RunUsageWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	runIDs, err := w.runUsageStore.ListPendingRunIDsForCompletedRuns(ctx)
	if err != nil {
		return nil, err
	}

	operands := make([]worker.Operand, 0, len(runIDs))
	for _, runID := range runIDs {
		operands = append(operands, RunUsageOperand{ID: runID})
	}
	return operands, nil
}

func (w *RunUsageWorker) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	runID := operand.(RunUsageOperand).ID

	run, err := w.runsStore.Get(ctx, runID)
	switch {
	case apperrors.IsNotFound(err):
		return worker.Result{}, nil
	case err != nil:
		return worker.Result{}, fmt.Errorf("load run %s: %w", runID, err)
	}
	if run.Status.CompletedAt == nil {
		return worker.Result{}, nil
	}
	// bifrost takes around 15 secs to compute the usage for a VK run.
	if wait := time.Until(run.Status.CompletedAt.Add(GatewayLogSettlePeriod)); wait > 0 {
		return worker.Result{RequeueAfter: wait}, nil
	}

	done, err := w.recorder.InternalRecordRunUsage(ctx, runID)
	switch {
	case err != nil:
		return worker.Result{}, fmt.Errorf("record usage for run %s: %w", runID, err)
	case !done:
		w.Logger().WithField("run_id", runID).Debug(ctx, "gateway requests still processing")
		return worker.Result{RequeueAfter: GatewayLogSettlePeriod}, nil
	}

	w.Logger().WithField("run_id", runID).Info(ctx, "run usage done")
	return worker.Result{}, nil
}
