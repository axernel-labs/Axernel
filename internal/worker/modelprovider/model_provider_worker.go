package modelprovider

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

const (
	ModelProviderWorkerName   = "model-providers"
	PeriodicReconcileInterval = 15 * time.Minute
)

type ModelProviderOperand struct {
	ID string
}

type ModelProvidersStore interface {
	Get(ctx context.Context, providerID string) (*models.ModelProvider, error)
	ListUnsynchronizedIDs(ctx context.Context) ([]string, error)
}

type ModelGateway interface {
	InternalSynchronizeProvider(ctx context.Context, providerID string) error
}

type ModelProviderWorkerSpec struct {
	ProvidersStore ModelProvidersStore
	Gateway        ModelGateway
}

type ModelProviderWorker struct {
	worker.BaseWorker

	providersStore ModelProvidersStore
	gateway        ModelGateway
}

var _ worker.Worker = (*ModelProviderWorker)(nil)
var _ worker.PeriodicReconcilable = (*ModelProviderWorker)(nil)

func NewModelProviderWorker(spec ModelProviderWorkerSpec) *ModelProviderWorker {
	return &ModelProviderWorker{
		BaseWorker:     worker.NewBaseWorker(ModelProviderWorkerName),
		providersStore: spec.ProvidersStore,
		gateway:        spec.Gateway,
	}
}

func (w *ModelProviderWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *ModelProviderWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	providerIDs, err := w.providersStore.ListUnsynchronizedIDs(ctx)
	if err != nil {
		return nil, err
	}

	operands := make([]worker.Operand, 0, len(providerIDs))
	for _, providerID := range providerIDs {
		operands = append(operands, ModelProviderOperand{ID: providerID})
	}

	return operands, nil
}

func (w *ModelProviderWorker) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	providerID := operand.(ModelProviderOperand).ID

	provider, err := w.providersStore.Get(ctx, providerID)
	switch {
	case apperrors.IsNotFound(err):
		return worker.Result{}, nil
	case err != nil:
		return worker.Result{}, fmt.Errorf("load model provider %s: %w", providerID, err)
	case provider.IsGatewaySynced():
		return worker.Result{}, nil
	}

	if err := w.gateway.InternalSynchronizeProvider(ctx, providerID); err != nil {
		return worker.Result{}, fmt.Errorf("synchronize model provider %s: %w", providerID, err)
	}

	w.Logger().WithField("provider_id", providerID).Info(ctx, "model provider synchronized")
	return worker.Result{}, nil
}
