package modelusagepolicy

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

const (
	ModelUsagePolicyWorkerName = "model-usage-policies"
	PeriodicReconcileInterval  = 15 * time.Minute
)

type ModelUsagePolicyOperand struct {
	ID string
}

type ModelUsagePoliciesStore interface {
	Get(ctx context.Context, policyID string) (*models.ModelUsagePolicy, error)
	ListUnsynchronizedIDs(ctx context.Context) ([]string, error)
}

type ModelGateway interface {
	InternalSynchronizePolicy(ctx context.Context, policyID string) error
}

type ModelUsagePolicyWorkerSpec struct {
	PoliciesStore ModelUsagePoliciesStore
	Gateway       ModelGateway
}

type ModelUsagePolicyWorker struct {
	worker.BaseWorker

	policiesStore ModelUsagePoliciesStore
	gateway       ModelGateway
}

var _ worker.Worker = (*ModelUsagePolicyWorker)(nil)
var _ worker.PeriodicReconcilable = (*ModelUsagePolicyWorker)(nil)

func NewModelUsagePolicyWorker(spec ModelUsagePolicyWorkerSpec) *ModelUsagePolicyWorker {
	return &ModelUsagePolicyWorker{
		BaseWorker:    worker.NewBaseWorker(ModelUsagePolicyWorkerName),
		policiesStore: spec.PoliciesStore,
		gateway:       spec.Gateway,
	}
}

func (w *ModelUsagePolicyWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *ModelUsagePolicyWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	policyIDs, err := w.policiesStore.ListUnsynchronizedIDs(ctx)
	if err != nil {
		return nil, err
	}

	w.Logger().
		WithField("policy_count", len(policyIDs)).
		Debug(ctx, "discovered model usage policies requiring synchronization")

	operands := make([]worker.Operand, 0, len(policyIDs))
	for _, policyID := range policyIDs {
		operands = append(operands, ModelUsagePolicyOperand{ID: policyID})
	}

	return operands, nil
}

func (w *ModelUsagePolicyWorker) Execute(
	ctx context.Context,
	operand worker.Operand,
) (worker.Result, error) {
	policyID := operand.(ModelUsagePolicyOperand).ID
	log := w.Logger().WithField("policy_id", policyID)

	log.Debug(ctx, "reconciling model usage policy")

	policy, err := w.policiesStore.Get(ctx, policyID)
	switch {
	case apperrors.IsNotFound(err):
		log.Debug(ctx, "model usage policy no longer exists")
		return worker.Result{}, nil
	case err != nil:
		return worker.Result{}, fmt.Errorf("load model usage policy %s: %w", policyID, err)
	}

	log = log.
		WithField("org_id", policy.OrgID).
		WithField("generation", policy.Generation)

	if policy.IsGatewaySynced() {
		log.Debug(ctx, "model usage policy already synchronized")
		return worker.Result{}, nil
	}

	log.Debug(ctx, "synchronizing model usage policy")

	if err := w.gateway.InternalSynchronizePolicy(ctx, policyID); err != nil {
		log.Error(ctx, "failed to synchronize model usage policy: %v", err)
		return worker.Result{}, fmt.Errorf("synchronize model usage policy %s: %w", policyID, err)
	}

	log.Info(ctx, "model usage policy synchronized")
	return worker.Result{}, nil
}
