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
	credentialsRetryInterval  = time.Minute
)

type ModelProviderOperand struct {
	ID string
}

type ModelProvidersStore interface {
	Get(ctx context.Context, providerID string) (*models.ModelProvider, error)
	ListUnsynchronizedIDs(ctx context.Context) ([]string, error)
	ListUncheckedCredentialIDs(ctx context.Context) ([]string, error)
	ListRetiringIDs(ctx context.Context) ([]string, error)
}

type SyncOutcome string

const (
	SyncOutcomeSynced   SyncOutcome = "synced"
	SyncOutcomeRejected SyncOutcome = "rejected"
	SyncOutcomeChanged  SyncOutcome = "changed"
)

type ModelGateway interface {
	InternalSynchronizeProvider(ctx context.Context, providerID string) (SyncOutcome, error)
	InternalCheckProviderCredentials(ctx context.Context, providerID string) (retry bool, err error)
	InternalRemoveProvider(ctx context.Context, providerID string) error
}

type ModelProviderRetirements interface {
	InternalCompleteRetirement(ctx context.Context, providerID string) error
}

type ModelProviderWorkerSpec struct {
	GatewayEnabled bool
	ProvidersStore ModelProvidersStore
	Gateway        ModelGateway
	Retirements    ModelProviderRetirements
}

type ModelProviderWorker struct {
	worker.BaseWorker

	gatewayEnabled bool
	providersStore ModelProvidersStore
	gateway        ModelGateway
	retirements    ModelProviderRetirements
}

var _ worker.Worker = (*ModelProviderWorker)(nil)
var _ worker.PeriodicReconcilable = (*ModelProviderWorker)(nil)

func NewModelProviderWorker(spec ModelProviderWorkerSpec) *ModelProviderWorker {
	return &ModelProviderWorker{
		BaseWorker:     worker.NewBaseWorker(ModelProviderWorkerName),
		gatewayEnabled: spec.GatewayEnabled,
		providersStore: spec.ProvidersStore,
		gateway:        spec.Gateway,
		retirements:    spec.Retirements,
	}
}

func (w *ModelProviderWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *ModelProviderWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	providerIDs, err := w.providersStore.ListRetiringIDs(ctx)
	if err != nil {
		return nil, err
	}
	if w.gatewayEnabled {
		unsynchronizedIDs, err := w.providersStore.ListUnsynchronizedIDs(ctx)
		if err != nil {
			return nil, err
		}
		providerIDs = append(providerIDs, unsynchronizedIDs...)

		uncheckedIDs, err := w.providersStore.ListUncheckedCredentialIDs(ctx)
		if err != nil {
			return nil, err
		}
		providerIDs = append(providerIDs, uncheckedIDs...)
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
	case provider.DeletedAt != nil:
		return worker.Result{}, nil
	case provider.IsRetired():
		return worker.Result{}, w.removeRetiredProvider(ctx, providerID)
	case !w.gatewayEnabled, provider.IsGatewaySynced() && provider.HasCredentialsResult():
		return worker.Result{}, nil
	case provider.IsGatewaySynced():
		return w.checkCredentials(ctx, providerID)
	}

	outcome, err := w.gateway.InternalSynchronizeProvider(ctx, providerID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("synchronize model provider %s: %w", providerID, err)
	}

	log := w.Logger().WithField("provider_id", providerID)
	switch outcome {
	case SyncOutcomeChanged:
		log.Debug(ctx, "model provider changed during synchronization; synchronizing again")
		return worker.Result{Requeue: true}, nil
	case SyncOutcomeRejected:
		log.Warn(ctx, "gateway rejected the model provider; see its GatewaySynced condition")
		return worker.Result{}, nil
	case SyncOutcomeSynced:
		log.Info(ctx, "model provider synchronized")
		return w.checkCredentials(ctx, providerID)
	default:
		return worker.Result{}, fmt.Errorf("synchronize model provider %s: unexpected outcome %q", providerID, outcome)
	}
}

func (w *ModelProviderWorker) checkCredentials(ctx context.Context, providerID string) (worker.Result, error) {
	retry, err := w.gateway.InternalCheckProviderCredentials(ctx, providerID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("check model provider %s credentials: %w", providerID, err)
	}
	if retry {
		return worker.Result{RequeueAfter: credentialsRetryInterval}, nil
	}
	return worker.Result{}, nil
}

func (w *ModelProviderWorker) removeRetiredProvider(ctx context.Context, providerID string) error {
	if w.gatewayEnabled {
		if err := w.gateway.InternalRemoveProvider(ctx, providerID); err != nil {
			return fmt.Errorf("remove retired model provider %s from gateway: %w", providerID, err)
		}
	}
	if err := w.retirements.InternalCompleteRetirement(ctx, providerID); err != nil {
		return fmt.Errorf("complete model provider %s retirement: %w", providerID, err)
	}

	w.Logger().WithField("provider_id", providerID).Info(ctx, "model provider retired")
	return nil
}
