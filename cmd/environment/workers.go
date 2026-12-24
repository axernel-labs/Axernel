package environment

import (
	"fmt"

	"github.com/axernel-labs/axernel/internal/compute"
	"github.com/axernel-labs/axernel/internal/stores/pgstore"
	"github.com/axernel-labs/axernel/internal/worker/checkpointreaper"
	"github.com/axernel-labs/axernel/internal/worker/computeinstance"
	"github.com/axernel-labs/axernel/internal/worker/imagepreload"
	"github.com/axernel-labs/axernel/internal/worker/modelprovider"
	"github.com/axernel-labs/axernel/internal/worker/modelusagepolicy"
	runworker "github.com/axernel-labs/axernel/internal/worker/run"
	"github.com/axernel-labs/axernel/internal/worker/runusage"
	"github.com/axernel-labs/axernel/pkg/worker/workermanager"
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
	workerRegisterFns := []func() error{
		e.registerImagePreloadWorker,
		e.registerComputeInstanceWorker,
		e.registerModelProviderWorker,
		e.registerModelUsagePolicyWorker,
		e.registerRunUsageWorker,
		e.registerCheckpointReaper,
		e.registerRunWorker,
	}

	for _, fn := range workerRegisterFns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}

func (e *environmentImpl) registerRunWorker() error {
	runsStore := pgstore.NewRunStore(pgstore.RunStoreSpec{SessionFactory: e.DBSession})
	sessionsStore := pgstore.NewSessionStore(pgstore.SessionStoreSpec{SessionFactory: e.DBSession})
	providersStore := pgstore.NewComputeProviderStore(pgstore.ComputeProviderStoreSpec{SessionFactory: e.DBSession})
	instancesStore := pgstore.NewComputeInstanceStore(pgstore.ComputeInstanceStoreSpec{SessionFactory: e.DBSession})
	organisationResolver := pgstore.NewOrganisationResolver(pgstore.OrganisationResolverSpec{SessionFactory: e.DBSession})

	checkpoints := pgstore.NewRunCheckpointStore(pgstore.RunCheckpointStoreSpec{SessionFactory: e.DBSession})
	runWorker := runworker.NewRunWorker(runworker.RunWorkerSpec{
		RunCheckpointStore:    checkpoints,
		RunsStore:             runsStore,
		SessionsStore:         sessionsStore,
		ProvidersStore:        providersStore,
		InstancesStore:        instancesStore,
		OrganisationResolver:  organisationResolver,
		SessionStatusRecorder: e.Services.SessionService,
		ArtifactPublisher:     e.Services.ArtifactService,
		ComputeInstances:      e.Services.ComputeInstanceService,
		ComputeProvider:       e.Services.ComputeProviderOperationsService,
		StatusRecorder:        e.Services.RunService,
		StorageBackend:        e.StorageBackend,
		RunCheckpointService:  e.Services.RunCheckpointService,
		Supervisor:            e.Services.SupervisorService,
		Assigner:              e.Services.SupervisorRunAssigner,
		GatewayEnabled:        e.Config.GatewayEnabled,
		ModelGateway:          e.Services.ModelGatewayService,
		MCPAccess:             e.Services.MCPAccessService,
		RunUsage:              e.Services.RunUsageService,
	})

	if err := e.WorkerManager.RegisterWorker(runWorker, runworker.RunOperand{}); err != nil {
		return fmt.Errorf("register run worker: %w", err)
	}
	return nil
}

func (e *environmentImpl) registerModelProviderWorker() error {
	providersStore := pgstore.NewModelProviderStore(pgstore.ModelProviderStoreSpec{
		SessionFactory: e.DBSession,
	})
	providerWorker := modelprovider.NewModelProviderWorker(modelprovider.ModelProviderWorkerSpec{
		GatewayEnabled: e.Config.GatewayEnabled,
		ProvidersStore: providersStore,
		Gateway:        e.Services.ModelGatewayService,
		Retirements:    e.Services.ModelProviderService,
	})

	if err := e.WorkerManager.RegisterWorker(providerWorker, modelprovider.ModelProviderOperand{}); err != nil {
		return fmt.Errorf("register model provider worker: %w", err)
	}

	return nil
}

func (e *environmentImpl) registerImagePreloadWorker() error {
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
			Preloaders:     compute.NewImagePreloaders(compute.ImagePreloadersSpec{Credentials: e.Services.SecretService}),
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

func (e *environmentImpl) registerComputeInstanceWorker() error {
	instancesStore := pgstore.NewComputeInstanceStore(pgstore.ComputeInstanceStoreSpec{
		SessionFactory: e.DBSession,
	})

	instanceWorker := computeinstance.NewComputeInstanceWorker(computeinstance.ComputeInstanceWorkerSpec{
		InstancesStore: instancesStore,
		Provider:       e.Services.ComputeProviderOperationsService,
		StatusRecorder: e.Services.ComputeInstanceService,
	})

	if err := e.WorkerManager.RegisterWorker(instanceWorker, computeinstance.ComputeInstanceOperand{}); err != nil {
		return fmt.Errorf("register compute instance worker: %w", err)
	}
	return nil
}

func (e *environmentImpl) registerModelUsagePolicyWorker() error {
	if !e.Config.GatewayEnabled {
		return nil
	}

	policiesStore := pgstore.NewModelUsagePolicyStore(pgstore.ModelUsagePolicyStoreSpec{
		SessionFactory: e.DBSession,
	})
	policyWorker := modelusagepolicy.NewModelUsagePolicyWorker(modelusagepolicy.ModelUsagePolicyWorkerSpec{
		PoliciesStore: policiesStore,
		Gateway:       e.Services.ModelGatewayService,
	})

	if err := e.WorkerManager.RegisterWorker(policyWorker, modelusagepolicy.ModelUsagePolicyOperand{}); err != nil {
		return fmt.Errorf("register model usage policy worker: %w", err)
	}

	return nil
}

func (e *environmentImpl) registerRunUsageWorker() error {
	if !e.Config.GatewayEnabled {
		return nil
	}

	runUsageStore := pgstore.NewRunUsageStore(pgstore.RunUsageStoreSpec{SessionFactory: e.DBSession})
	runsStore := pgstore.NewRunStore(pgstore.RunStoreSpec{SessionFactory: e.DBSession})
	usageWorker := runusage.NewRunUsageWorker(runusage.RunUsageWorkerSpec{
		RunUsageStore: runUsageStore,
		RunsStore:     runsStore,
		Recorder:      e.Services.RunUsageService,
	})

	if err := e.WorkerManager.RegisterWorker(usageWorker, runusage.RunUsageOperand{}); err != nil {
		return fmt.Errorf("register run usage worker: %w", err)
	}
	return nil
}

func (e *environmentImpl) registerCheckpointReaper() error {
	sessionsStore := pgstore.NewSessionStore(pgstore.SessionStoreSpec{SessionFactory: e.DBSession})
	projectsStore := pgstore.NewProjectStore(pgstore.ProjectStoreSpec{SessionFactory: e.DBSession})
	checkpointStore := pgstore.NewRunCheckpointStore(pgstore.RunCheckpointStoreSpec{SessionFactory: e.DBSession})

	reaper := checkpointreaper.NewCheckpointReaper(checkpointreaper.CheckpointReaperSpec{
		SessionStore:    sessionsStore,
		ProjectStore:    projectsStore,
		CheckpointStore: checkpointStore,
		StorageBackend:  e.StorageBackend,
	})
	if err := e.WorkerManager.RegisterWorker(reaper, checkpointreaper.CheckpointReaperOperand{}); err != nil {
		return fmt.Errorf("register checkpoint reaper: %w", err)
	}
	return nil
}
