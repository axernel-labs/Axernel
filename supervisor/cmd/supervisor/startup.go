package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker/workermanager"
	"github.com/axernel-labs/axernel/supervisor/cmd/server"
	"github.com/axernel-labs/axernel/supervisor/internal/artifacts"
	"github.com/axernel-labs/axernel/supervisor/internal/attachments"
	"github.com/axernel-labs/axernel/supervisor/internal/checkpoints"
	"github.com/axernel-labs/axernel/supervisor/internal/config"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/runnerprocess"
	"github.com/axernel-labs/axernel/supervisor/internal/runoutcome"
	"github.com/axernel-labs/axernel/supervisor/internal/services"
	"github.com/axernel-labs/axernel/supervisor/internal/skills"
	"github.com/axernel-labs/axernel/supervisor/internal/stores/sqlite"
	runworker "github.com/axernel-labs/axernel/supervisor/internal/worker"
)

const shutdownTimeout = 10 * time.Second

func run(ctx context.Context, cfg config.SupervisorConfig, log logger.Logger) (runErr error) {
	if err := prepareDirectories(cfg); err != nil {
		return err
	}
	artifactDirectories := artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{
		Root: cfg.Runner.ArtifactDirectory, OwnerUID: runnerUID, OwnerGID: runnerGID,
	})
	if err := artifactDirectories.PrepareRoot(); err != nil {
		return fmt.Errorf("prepare artifact root %q: %w", cfg.Runner.ArtifactDirectory, err)
	}

	store, err := sqlite.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("open supervisor database: %w", err)
	}
	events := sqlite.NewRunEventStore(store)
	audit := sqlite.NewRunAuditStore(store)
	submissions := sqlite.NewRunSubmissionStore(store)
	workerMgr := workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
		MaxConcurrentReconciles: cfg.MaxConcurrentReconciles, Logger: log,
	})
	runService := services.NewRunService(services.RunServiceSpec{Runs: store, Submissions: submissions, Queue: workerMgr})
	submissionService := services.NewSubmissionService(services.SubmissionServiceSpec{
		Runs: store, Submissions: submissions,
		Artifacts: artifacts.NewFilesystemVerifier(artifactDirectories),
	})

	// Also stop runners when startup or HTTP serving fails without a signal.
	runnerCtx, stopRunners := context.WithCancel(ctx)
	defer stopRunners()

	// callbacks from runner observer to enqueue the run
	enqueueRun := func(runID string) error { return workerMgr.Enqueue(runworker.RunOperand{ID: runID}) }
	observer := runnerprocess.NewObserver(runnerprocess.ObserverSpec{
		Events: events, Audit: audit, Logger: log,
		OnEventSaved: func(_ context.Context, runID string, eventType models.RunnerEventType) error {
			switch eventType {
			case models.RunnerEventSessionReady, models.RunnerEventExecutionStarted:
				return enqueueRun(runID)
			default:
				return nil
			}
		},
	})

	skillsResolver := skills.NewResolver(skills.PrepareSpec{
		HTTPClient: http.DefaultClient,
		Installation: skills.InstallSpec{
			InstallationDirectory: filepath.Join(cfg.Runner.WorkingDirectory, ".axernel", "skills"),
			OwnerUID:              runnerUID, OwnerGID: runnerGID,
		},
	})
	processes := runnerprocess.NewManager(runnerCtx, runnerprocess.ManagerSpec{
		Executables: map[models.AgentRunner]string{
			models.AgentRunnerPi:      "/axernel/bin/pi-runner",
			models.AgentRunnerStrands: "/axernel/bin/strands-runner",
		},
		Attachments:         attachments.NewFilesystemValidator(cfg.Runner.WorkingDirectory),
		RunnerConfig:        cfg.Runner,
		Observer:            observer,
		Skills:              skillsResolver,
		ArtifactDirectories: artifactDirectories,
		Diagnostics:         os.Stderr,
		Logger:              log,
		EnqueueRun:          enqueueRun,
	})
	outcomes := runoutcome.NewEvaluator(runoutcome.EvaluatorSpec{
		Events: events, Submissions: submissions,
	})
	checkpointer := checkpoints.NewRunCapturer(checkpoints.RunCapturerSpec{
		WorkspaceDirectory:  cfg.Runner.WorkingDirectory,
		SessionDirectory:    cfg.Runner.SessionDirectory,
		CheckpointDirectory: cfg.CheckpointDirectory,
		Capturer:            checkpoints.NewFilesystemCapturer(),
	})
	worker := runworker.NewRunWorker(runworker.RunWorkerSpec{
		RunsStore:    store,
		Events:       events,
		Service:      runService,
		Execution:    processes,
		Outcomes:     outcomes,
		Checkpointer: checkpointer,
		Logger:       log,
	})
	if err := workerMgr.RegisterWorker(worker, runworker.RunOperand{}); err != nil {
		return errors.Join(err, store.Close())
	}
	serverSpec := server.ServerSpec{
		SupervisorService: services.NewSupervisorService(store),
		APIToken:          cfg.APIToken,
		RunService:        runService, SubmissionService: submissionService,
		RunStreamService: services.NewRunStreamService(services.RunStreamServiceSpec{Runs: store, Events: events, Audit: audit}),
	}
	backendServer, err := server.NewBackendServer(cfg.ListenAddress, serverSpec)
	if err != nil {
		return errors.Join(err, store.Close())
	}
	runnerServer, err := server.NewRunnerServer(cfg.RunnerListenAddress, serverSpec)
	if err != nil {
		return errors.Join(err, store.Close())
	}
	backendListener, err := backendServer.Listen()
	if err != nil {
		return errors.Join(fmt.Errorf("listen for supervisor requests: %w", err), store.Close())
	}
	defer backendListener.Close()
	runnerListener, err := runnerServer.Listen()
	if err != nil {
		return errors.Join(fmt.Errorf("listen for runner requests: %w", err), store.Close())
	}
	defer runnerListener.Close()

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		httpErr := errors.Join(backendServer.Shutdown(shutdownCtx), runnerServer.Shutdown(shutdownCtx))
		if httpErr != nil {
			httpErr = errors.Join(httpErr, backendServer.Close(), runnerServer.Close())
		}
		workerMgr.Stop()
		stopRunners()
		processErr := processes.Shutdown(shutdownCtx)
		if shutdownErr := errors.Join(httpErr, processErr); shutdownErr != nil {
			runErr = errors.Join(runErr, shutdownErr)
			return
		}
		runErr = errors.Join(runErr, store.Close())
	}()

	httpFinished := make(chan error, 2)
	go func() { httpFinished <- backendServer.Serve(backendListener) }()
	go func() { httpFinished <- runnerServer.Serve(runnerListener) }()
	if err := workerMgr.Start(); err != nil {
		return fmt.Errorf("start supervisor workers: %w", err)
	}
	log.Info(ctx, "backend routes listening on %s", backendListener.Addr())
	log.Info(ctx, "runner routes listening on %s", runnerListener.Addr())
	select {
	case <-ctx.Done():
		return nil
	case err := <-httpFinished:
		return err
	}
}
