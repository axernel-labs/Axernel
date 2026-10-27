package environment

import (
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/compute"
	"github.com/Stackdome/Axernel-Strands/internal/stores/pgstore"
	"github.com/Stackdome/Axernel-Strands/internal/worker/imagepreload"
	"github.com/Stackdome/Axernel-Strands/pkg/worker/workermanager"
)

const maxConcurrentReconciles = 5

func (e *environmentImpl) initializeWorkerManager() {
	e.WorkerManager = workermanager.NewWorkerManager(
		workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: maxConcurrentReconciles,
			Logger:                  e.Logger,
		},
	)
}

func (e *environmentImpl) registerWorkers() error {
	preloadsStore := pgstore.NewImagePreloadStore(pgstore.ImagePreloadStoreSpec{
		SessionFactory: e.DBSession,
	})
	providersStore := pgstore.NewComputeProviderStore(pgstore.ComputeProviderStoreSpec{
		SessionFactory: e.DBSession,
	})

	preloadWorker := imagepreload.NewImagePreloadWorker(
		imagepreload.ImagePreloadWorkerSpec{
			PreloadsStore:  preloadsStore,
			ProvidersStore: providersStore,
			Discovery:      e.Services.ImagePreloadService,
			Preloaders:     compute.NewImagePreloaders(),
		},
	)

	if err := e.WorkerManager.RegisterWorker(
		preloadWorker,
		imagepreload.ImagePreloadOperand{},
	); err != nil {
		return fmt.Errorf("register image preload worker: %w", err)
	}

	return nil
}
