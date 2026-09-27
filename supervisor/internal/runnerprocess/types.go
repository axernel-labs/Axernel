package runnerprocess

import (
	"context"
	"io"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// Process is an already-started runner. The caller owns its creation.
type Process interface {
	Stdout() io.Reader
	Audit() io.Reader
	Wait() error
}

// RecordStore saves the runner's two independent streams.
type RecordStore interface {
	AppendEvent(context.Context, models.RunnerEventRecord) error
	AppendAudit(context.Context, models.RunnerAuditRecord) error
}

// Observation is what the reconciler needs to inspect after the child exits.
type Observation struct {
	TerminalStatus models.RunnerExecutionStatus
	EventError     error
	AuditError     error
	ProcessError   error
}
