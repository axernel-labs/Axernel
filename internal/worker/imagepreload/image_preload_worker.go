package imagepreload

import (
	"context"
	"errors"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ImagePreloadWorkerName    = "image-preloads"
	PeriodicReconcileInterval = 15 * time.Minute
)

type ImagePreloadWorkerSpec struct {
	PreloadsStore  stores.ImagePreloadStore
	ProvidersStore stores.ComputeProviderStore
	Discovery      ImagePreloadDiscovery
	Preloaders     ImagePreloaders
}

type ImagePreloadWorker struct {
	worker.BaseWorker
	preloadsStore  stores.ImagePreloadStore
	providersStore stores.ComputeProviderStore
	discovery      ImagePreloadDiscovery
	preloaders     ImagePreloaders
}

var _ worker.Worker = (*ImagePreloadWorker)(nil)
var _ worker.PeriodicReconcilable = (*ImagePreloadWorker)(nil)

func NewImagePreloadWorker(spec ImagePreloadWorkerSpec) *ImagePreloadWorker {
	return &ImagePreloadWorker{
		BaseWorker:     worker.NewBaseWorker(ImagePreloadWorkerName),
		preloadsStore:  spec.PreloadsStore,
		providersStore: spec.ProvidersStore,
		discovery:      spec.Discovery,
		preloaders:     spec.Preloaders,
	}
}

func (w *ImagePreloadWorker) Interval() time.Duration {
	return PeriodicReconcileInterval
}

func (w *ImagePreloadWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	ids, err := w.discovery.Discover(ctx)
	if err != nil {
		return nil, err
	}

	w.Logger().WithField("preload_count", len(ids)).Debug(ctx, "discovered image preloads")

	operands := make([]worker.Operand, 0, len(ids))
	for _, id := range ids {
		operands = append(operands, ImagePreloadOperand{ID: id})
	}
	return operands, nil
}

func (w *ImagePreloadWorker) Execute(
	ctx context.Context,
	operand worker.Operand,
) (worker.Result, error) {
	id := operand.(ImagePreloadOperand).ID

	preload, err := w.preloadsStore.Get(ctx, id)
	if apperrors.IsNotFound(err) {
		w.Logger().WithField("preload_id", id).Debug(ctx, "image preload no longer exists")
		return worker.Result{}, nil
	}
	if err != nil {
		return worker.Result{}, fmt.Errorf("load image preload %s: %w", id, err)
	}

	provider, err := w.providersStore.Get(ctx, preload.ProviderID)
	if err != nil {
		return worker.Result{}, fmt.Errorf("load provider %s for image preload %s: %w", preload.ProviderID, id, err)
	}
	if !provider.PreloadImages {
		w.Logger().WithFields(map[string]any{"preload_id": id, "provider_id": provider.ID}).
			Debug(ctx, "image preloading is disabled for provider")
		return worker.Result{}, nil
	}
	if provider.DeletionTimestamp != nil {
		w.Logger().WithFields(map[string]any{
			"preload_id": id, "provider_id": provider.ID,
		}).Debug(ctx, "skipping image preload for deleting provider")
		return worker.Result{}, nil
	}

	attemptLogger := w.Logger().WithFields(map[string]any{
		"preload_id":  id,
		"provider_id": provider.ID,
		"image":       preload.Image,
	})
	startedAt := time.Now()
	attemptLogger.Debug(ctx, "reconciling image preload")

	if err := w.reconcilePreload(ctx, preload, provider); err != nil {
		return worker.Result{}, fmt.Errorf("reconcile image preload %s on provider %s: %w", id, provider.ID, err)
	}

	attemptLogger.WithField("duration_ms", time.Since(startedAt).Milliseconds()).Info(ctx, "image preload completed")
	return worker.Result{}, nil
}

func (w *ImagePreloadWorker) reconcilePreload(
	ctx context.Context,
	preload *models.ImagePreload,
	provider *models.ComputeProvider,
) (reconcileErr error) {
	preloader, err := w.preloaders.New(ctx, provider)
	if err != nil {
		return w.recordFailure(ctx, preload, err)
	}
	defer func() {
		if err := preloader.Close(); err != nil {
			reconcileErr = errors.Join(reconcileErr, fmt.Errorf("close image preloader: %w", err))
		}
	}()

	if err := w.recordCondition(
		ctx,
		preload,
		metav1.ConditionFalse,
		models.ImagePreloadReasonPulling,
		"Image preloading is in progress.",
	); err != nil {
		return err
	}

	if err := preloader.PreloadImage(ctx, preload.Image); err != nil {
		return w.recordFailure(ctx, preload, err)
	}

	return w.recordCondition(
		ctx,
		preload,
		metav1.ConditionTrue,
		models.ImagePreloadReasonImageAvailable,
		"Image preloading completed successfully.",
	)
}

func (w *ImagePreloadWorker) recordFailure(
	ctx context.Context,
	preload *models.ImagePreload,
	cause error,
) error {
	statusErr := w.recordCondition(
		ctx,
		preload,
		metav1.ConditionFalse,
		models.ImagePreloadReasonPullFailed,
		fmt.Sprintf("Image preloading failed and will be retried: %s", cause.Error()),
	)

	return errors.Join(cause, statusErr)
}

func (w *ImagePreloadWorker) recordCondition(
	ctx context.Context,
	preload *models.ImagePreload,
	status metav1.ConditionStatus,
	reason string,
	message string,
) error {
	meta.SetStatusCondition(&preload.Status.Conditions, metav1.Condition{
		Type:    models.ImagePreloadReadyCondition,
		Status:  status,
		Reason:  reason,
		Message: message,
	})

	return w.preloadsStore.UpdateStatus(ctx, preload.ID, preload.Status)
}
