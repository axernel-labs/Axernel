package runoutcome

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type EvaluatorSpec struct {
	Events      stores.RunEventStore
	Submissions stores.RunSubmissionStore
}

type evaluator struct {
	events      stores.RunEventStore
	submissions stores.RunSubmissionStore
}

func NewEvaluator(spec EvaluatorSpec) *evaluator {
	return &evaluator{events: spec.Events, submissions: spec.Submissions}
}

// Evaluate reads the current attempt's facts without changing status.
func (e *evaluator) Evaluate(ctx context.Context, run models.Run, process runnerprocess.ProcessObservation) (Decision, error) {
	event, err := e.events.ExecutionFinishedEvent(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return Decision{}, fmt.Errorf("read final event for run %s: %w", run.ID, err)
	}
	submission, err := e.submissions.Get(ctx, run.ID, run.Status.RunAttempt)
	if err != nil {
		return Decision{}, fmt.Errorf("read accepted submission for run %s: %w", run.ID, err)
	}
	return decide(event, process, submission != nil), nil
}
