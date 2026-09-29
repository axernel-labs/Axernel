package runnerprocess

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/config"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
)

type ProcessObserver interface {
	Observe(ctx context.Context, runID string, runAttempt int, process Process) Observation
}

type ManagerSpec struct {
	RunnerConfig config.RunnerConfig
	Observer     ProcessObserver
	Diagnostics  io.Writer
	Logger       logger.Logger
	EnqueueRun   func(runID string) error
}

type Manager struct {
	ctx          context.Context
	runnerConfig config.RunnerConfig
	observer     ProcessObserver
	diagnostics  io.Writer
	logger       logger.Logger
	enqueueRun   func(runID string) error
	mu           sync.Mutex
	processes    map[string]*managedProcess
}

type managedProcess struct {
	process Process
	state   State
}

func NewManager(ctx context.Context, spec ManagerSpec) *Manager {
	return &Manager{
		ctx:          ctx,
		runnerConfig: spec.RunnerConfig,
		observer:     spec.Observer,
		diagnostics:  spec.Diagnostics,
		logger:       spec.Logger,
		enqueueRun:   spec.EnqueueRun,
		processes:    make(map[string]*managedProcess),
	}
}

func (m *Manager) Inspect(_ context.Context, runID string) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	process, found := m.processes[runID]
	if !found {
		return State{Phase: PhaseAbsent}, nil
	}
	return process.state, nil
}

func (m *Manager) Start(ctx context.Context, run models.Run, credentials map[string]string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	prepared, err := strandsrequest.Build(run, credentials, m.runnerConfig)
	if err != nil {
		return fmt.Errorf("build request for run %s: %w", run.ID, err)
	}
	// Keep the duplicate check, launch, and registration together.
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, found := m.processes[run.ID]; found && existing.state.Phase == PhaseRunning {
		return fmt.Errorf("runner process for run %s is already running", run.ID)
	}
	process, err := Launch(m.ctx, LaunchSpec{
		Executable: m.runnerConfig.RunnerExecutable, Request: prepared.Request,
		Environment: prepared.Environment, Diagnostics: m.diagnostics,
	})
	if err != nil {
		return fmt.Errorf("start runner for run %s: %w", run.ID, err)
	}
	m.processes[run.ID] = &managedProcess{
		process: process,
		state:   State{RunAttempt: run.Status.RunAttempt, Phase: PhaseRunning},
	}
	go m.observe(run.ID, run.Status.RunAttempt, process)
	return nil
}

func (m *Manager) observe(runID string, runAttempt int, process Process) {
	observation := m.observer.Observe(m.ctx, runID, runAttempt, process)
	m.recordExited(runID, runAttempt, observation)
	if err := m.enqueueRun(runID); err != nil {
		m.logger.WithField("run_id", runID).Error(m.ctx, "enqueue exited runner: %v", err)
	}
}

func (m *Manager) recordExited(runID string, runAttempt int, observation Observation) {
	m.mu.Lock()
	defer m.mu.Unlock()
	process, found := m.processes[runID]
	if !found || process.state.RunAttempt != runAttempt {
		return
	}
	process.state.Phase = PhaseExited
	process.state.Observation = observation
}
