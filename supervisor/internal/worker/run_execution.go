package runworker

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
)

type RunExecution interface {
	Inspect(ctx context.Context, runID string) (runnerprocess.State, error)
	Start(ctx context.Context, run models.Run, credentials map[string]string, session strandsrequest.Session) error
	Stop(ctx context.Context, runID string) error
}

type RunFinalizer interface {
	Finalize(ctx context.Context, run models.Run, observation runnerprocess.ProcessObservation) error
}
