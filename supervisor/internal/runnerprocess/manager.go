package runnerprocess

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"sync"

	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/supervisor/internal/config"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/runnerrequest"
)

var ErrRunnerUnavailable = errors.New("runner unavailable")

type ProcessObserver interface {
	Observe(ctx context.Context, runID string, runAttempt int, process Process) ProcessObservation
}

type AttachmentValidator interface {
	Validate(ctx context.Context, attachments []models.PreparedAttachment) error
}

type SkillResolver interface {
	Resolve(ctx context.Context, sources []models.SkillSource, resuming bool) ([]string, error)
}

type ArtifactDirectoryPreparer interface {
	Prepare(runID string) (string, error)
}

type ManagerSpec struct {
	Executables         map[models.AgentRunner]string
	RunnerConfig        config.RunnerConfig
	Attachments         AttachmentValidator
	Skills              SkillResolver
	ArtifactDirectories ArtifactDirectoryPreparer
	Observer            ProcessObserver
	Diagnostics         io.Writer
	Logger              logger.Logger
	EnqueueRun          func(runID string) error
}

type Manager struct {
	supervisorCtx       context.Context
	executables         map[models.AgentRunner]string
	runnerConfig        config.RunnerConfig
	attachments         AttachmentValidator
	skills              SkillResolver
	artifactDirectories ArtifactDirectoryPreparer
	observer            ProcessObserver
	diagnostics         io.Writer
	logger              logger.Logger
	enqueueRun          func(runID string) error
	mu                  sync.Mutex
	processes           map[string]*managedProcess
	shuttingDown        bool
}

type managedProcess struct {
	process Process
	state   State
	done    chan struct{}
}

func NewManager(supervisorCtx context.Context, spec ManagerSpec) *Manager {
	return &Manager{
		supervisorCtx:       supervisorCtx,
		executables:         spec.Executables,
		runnerConfig:        spec.RunnerConfig,
		attachments:         spec.Attachments,
		skills:              spec.Skills,
		artifactDirectories: spec.ArtifactDirectories,
		observer:            spec.Observer,
		diagnostics:         spec.Diagnostics,
		logger:              spec.Logger,
		enqueueRun:          spec.EnqueueRun,
		processes:           make(map[string]*managedProcess),
	}
}

func (m *Manager) Inspect(_ context.Context, runID string, runAttempt int) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	process, found := m.processes[runID]
	if !found {
		return State{Phase: PhaseAbsent}, nil
	}
	if process.state.Phase == PhaseExited && process.state.RunAttempt < runAttempt {
		return State{Phase: PhaseAbsent}, nil
	}
	return process.state, nil
}

func (m *Manager) Start(
	ctx context.Context,
	run models.Run,
	credentials map[string]string,
	session runnerrequest.Session,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	runner := run.Spec.Agent.Runner
	executable, ok := m.executables[runner]
	if !ok {
		return fmt.Errorf("%w: unsupported runner %q", ErrRunnerUnavailable, runner)
	}
	if _, err := exec.LookPath(executable); err != nil {
		return fmt.Errorf("%w: %q is not executable in this sandbox", ErrRunnerUnavailable, runner)
	}

	attachments := slices.Concat(run.Spec.Input.SessionAttachments, run.Spec.Input.Attachments)
	if err := m.attachments.Validate(ctx, attachments); err != nil {
		return fmt.Errorf("validate attachments for run %s: %w", run.ID, err)
	}
	skillDirectories, err := m.skills.Resolve(ctx, run.Spec.Agent.Skills, session.ID != nil)
	if err != nil {
		return fmt.Errorf("resolve skills for run %s: %w", run.ID, err)
	}
	artifactDirectory, err := m.artifactDirectories.Prepare(run.ID)
	if err != nil {
		return err
	}
	prepared, err := runnerrequest.Build(
		runnerrequest.BuildSpec{
			Run:               run,
			Credentials:       credentials,
			RunnerConfig:      m.runnerConfig,
			Session:           session,
			SkillDirectories:  skillDirectories,
			ArtifactDirectory: artifactDirectory,
		},
	)
	if err != nil {
		return fmt.Errorf("build request for run %s: %w", run.ID, err)
	}
	// Keep the duplicate check, launch, and registration together.
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.shuttingDown {
		return errors.New("runner process manager is shutting down")
	}
	if existing, found := m.processes[run.ID]; found && existing.state.Phase == PhaseRunning {
		return fmt.Errorf("runner process for run %s is already running", run.ID)
	}
	process, err := Launch(m.supervisorCtx, LaunchSpec{
		Executable:  executable,
		Request:     prepared.Request,
		Environment: prepared.Environment,
		Diagnostics: m.diagnostics,
	})
	if err != nil {
		return fmt.Errorf("start runner for run %s: %w", run.ID, err)
	}
	tracked := &managedProcess{
		process: process,
		done:    make(chan struct{}),
		state:   State{RunAttempt: run.Status.RunAttempt, Phase: PhaseRunning},
	}
	m.processes[run.ID] = tracked
	go func() {
		defer close(tracked.done)
		m.observe(run.ID, run.Status.RunAttempt, process)
	}()
	return nil
}

// Stop requests termination; the observer records exit after capture finishes.
func (m *Manager) Stop(ctx context.Context, runID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	tracked, found := m.processes[runID]
	if !found || tracked.state.Phase == PhaseExited {
		m.mu.Unlock()
		return nil
	}
	process := tracked.process
	m.mu.Unlock()

	if err := process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop runner for run %s: %w", runID, err)
	}
	return nil
}

func (m *Manager) observe(runID string, runAttempt int, process Process) {
	observation := m.observer.Observe(m.supervisorCtx, runID, runAttempt, process)
	m.recordExited(runID, runAttempt, observation)
	if err := m.enqueueRun(runID); err != nil {
		m.logger.WithField("run_id", runID).Error(m.supervisorCtx, "enqueue exited runner: %v", err)
	}
}

func (m *Manager) recordExited(runID string, runAttempt int, observation ProcessObservation) {
	m.mu.Lock()
	defer m.mu.Unlock()
	process, found := m.processes[runID]
	if !found || process.state.RunAttempt != runAttempt {
		return
	}
	process.state.Phase = PhaseExited
	process.state.Observation = observation
}

// Shutdown rejects new starts, terminates children, and waits for observation.
// A nil error confirms that observers no longer need the database.
func (m *Manager) Shutdown(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	m.shuttingDown = true
	processes := maps.Clone(m.processes)
	m.mu.Unlock()

	var shutdownErr error
	for runID, tracked := range processes {
		if err := tracked.process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			shutdownErr = errors.Join(shutdownErr, fmt.Errorf("stop runner for run %s: %w", runID, err))
		}
	}
	for _, tracked := range processes {
		select {
		case <-tracked.done:
		case <-ctx.Done():
			return errors.Join(shutdownErr, ctx.Err())
		}
	}
	return shutdownErr
}
