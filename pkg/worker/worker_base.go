package worker

import (
	"time"

	"k8s.io/client-go/util/workqueue"
)

// BaseWorker provides a named rate-limiting queue for a domain worker to embed.
type BaseWorker struct {
	name  string
	queue workqueue.TypedRateLimitingInterface[Operand]
}

func NewBaseWorker(name string) BaseWorker {
	return BaseWorker{
		name: name,
		queue: workqueue.NewTypedRateLimitingQueueWithConfig(
			workqueue.DefaultTypedControllerRateLimiter[Operand](),
			workqueue.TypedRateLimitingQueueConfig[Operand]{Name: name},
		),
	}
}

func (w *BaseWorker) Name() string {
	return w.name
}

func (w *BaseWorker) EnqueueNow(operand Operand) {
	w.queue.Add(operand)
}

func (w *BaseWorker) EnqueueAfter(operand Operand, after time.Duration) {
	w.queue.AddAfter(operand, after)
}

func (w *BaseWorker) WorkQueue() workqueue.TypedRateLimitingInterface[Operand] {
	return w.queue
}
