package worker

import (
	"context"
	"time"

	"k8s.io/client-go/util/workqueue"
)

// Operand identifies work. Concrete operands must be comparable so queues can deduplicate them.
type Operand interface{}

// Result tells the manager whether to reconcile the operand again.
type Result struct {
	Requeue      bool
	RequeueAfter time.Duration
}

// Worker reconciles queued operands. The manager owns Get, Done, and retry handling.
type Worker interface {
	Name() string
	GetInput(context.Context) ([]Operand, error)
	Execute(context.Context, Operand) (Result, error)
	EnqueueNow(Operand)
	EnqueueAfter(Operand, time.Duration)
	WorkQueue() workqueue.TypedRateLimitingInterface[Operand]
}
