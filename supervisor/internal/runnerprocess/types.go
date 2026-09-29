package runnerprocess

import (
	"io"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// Process is an already-started runner. The caller owns its creation.
type Process interface {
	Stdout() io.Reader
	Audit() io.Reader
	Wait() error
	Kill() error
}

type Phase string

const (
	PhaseAbsent  Phase = "absent"
	PhaseRunning Phase = "running"
	PhaseExited  Phase = "exited"
)

type State struct {
	RunAttempt  int
	Phase       Phase
	Observation Observation
}

// Observation is what the reconciler needs to inspect after the child exits.
type Observation struct {
	TerminalStatus models.RunnerExecutionStatus
	EventError     error
	AuditError     error
	ProcessError   error
}
