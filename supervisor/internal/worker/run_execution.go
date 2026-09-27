package runworker

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
)

// RunExecution owns the child process. Inspect must distinguish a child that needs
// starting from an exited child whose outcome still needs finalization. Start and
// Stop must be safe to repeat during reconciliation.
type RunExecution interface {
	Inspect(context.Context, string) (runnerprocess.State, error)
	Start(context.Context, models.Run) error
	Stop(context.Context, string) error
}

// RunOutcome turns an exited child and its saved records into a terminal run status.
// Finalize must be safe to repeat during reconciliation.
type RunOutcome interface {
	Finalize(context.Context, models.Run, runnerprocess.Observation) error
}
