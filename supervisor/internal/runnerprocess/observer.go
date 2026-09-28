package runnerprocess

import (
	"context"
	"io"
	"sync"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type Observer struct {
	events stores.RunEventStore
	audit  stores.RunAuditStore
	onExit func(runID string, result Observation)
}

func NewObserver(events stores.RunEventStore, audit stores.RunAuditStore, onExit func(string, Observation)) *Observer {
	return &Observer{events: events, audit: audit, onExit: onExit}
}

// Observe blocks until the child exits. The process owner calls it in a goroutine.
func (o *Observer) Observe(ctx context.Context, runID string, runAttempt int, process Process) {
	var (
		status   models.RunnerExecutionStatus
		eventErr error
		auditErr error
	)
	stdout := process.Stdout()
	audit := process.Audit()
	var readers sync.WaitGroup
	readers.Go(func() {
		status, eventErr = readEvents(ctx, runID, runAttempt, stdout, o.events)
		// drain the pipe so that the runner can continue running to exit
		if eventErr != nil {
			_, _ = io.Copy(io.Discard, stdout)
		}
	})
	readers.Go(func() {
		auditErr = readAudit(ctx, runID, runAttempt, audit, o.audit)
		// drain the pipe so that the runner can continue running to exit
		if auditErr != nil {
			_, _ = io.Copy(io.Discard, audit)
		}
	})
	readers.Wait()
	// Wait for the runner to exit
	processErr := process.Wait()
	o.onExit(runID, Observation{
		TerminalStatus: status,
		EventError:     eventErr,
		AuditError:     auditErr,
		ProcessError:   processErr,
	})
}
