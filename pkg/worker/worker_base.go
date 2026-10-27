package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"k8s.io/client-go/util/workqueue"
)

// BaseWorker provides a named rate-limiting queue for a domain worker to embed.
type BaseWorker struct {
	name   string
	logger logger.Logger
	queue  workqueue.TypedRateLimitingInterface[Operand]
}

func NewBaseWorker(name string) BaseWorker {
	return BaseWorker{
		name:   name,
		logger: logger.NewLogger().WithField("worker", name),
		queue: workqueue.NewTypedRateLimitingQueueWithConfig(
			workqueue.DefaultTypedControllerRateLimiter[Operand](),
			workqueue.TypedRateLimitingQueueConfig[Operand]{Name: name},
		),
	}
}

func (w *BaseWorker) Name() string {
	return w.name
}

func (w *BaseWorker) Logger() logger.Logger {
	return w.logger
}

func (w *BaseWorker) EnqueueNow(operand Operand) {
	w.queue.Add(operand)
	w.logger.WithFields(map[string]any{
		"operand_type": fmt.Sprintf("%T", operand),
		"queue_length": w.queue.Len(),
	}).Debug(context.Background(), "immediate enqueue requested")
}

func (w *BaseWorker) EnqueueAfter(operand Operand, after time.Duration) {
	w.queue.AddAfter(operand, after)
	w.logger.WithFields(map[string]any{
		"operand_type": fmt.Sprintf("%T", operand),
		"queue_length": w.queue.Len(),
		"delay":        after.String(),
	}).Debug(context.Background(), "delayed enqueue requested")
}

func (w *BaseWorker) WorkQueue() workqueue.TypedRateLimitingInterface[Operand] {
	return w.queue
}
