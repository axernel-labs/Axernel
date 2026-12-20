package workermanager

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"sync"
	"time"

	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker"
)

// Retries back off from 5ms and double, so this many take about five seconds.
const retriesBeforeError = 10

// A panic is a bug, not a dependency still starting, so it is an error at once.
var errWorkerPanicked = errors.New("worker panicked")

type WorkerManagerSpec struct {
	MaxConcurrentReconciles int
	Logger                  logger.Logger
}

// WorkerManager routes operand types to workers and runs their queues.
type WorkerManager struct {
	spec    WorkerManagerSpec
	mu      sync.RWMutex
	workers map[reflect.Type]worker.Worker
	started bool
	stopped bool
	cancel  context.CancelFunc
	wait    sync.WaitGroup
}

func NewWorkerManager(spec WorkerManagerSpec) *WorkerManager {
	return &WorkerManager{
		spec:    spec,
		workers: make(map[reflect.Type]worker.Worker),
	}
}

// RegisterWorker binds one comparable value type to a worker before Start.
func (m *WorkerManager) RegisterWorker(w worker.Worker, prototype worker.Operand) error {
	operandType := reflect.TypeOf(prototype)
	if operandType == nil || operandType.Kind() == reflect.Pointer || !operandType.Comparable() {
		return fmt.Errorf("worker %q operand must be a comparable value type", w.Name())
	}
	if periodic, ok := w.(worker.PeriodicReconcilable); ok && periodic.Interval() <= 0 {
		return fmt.Errorf("worker %q periodic interval must be positive", w.Name())
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started || m.stopped {
		return errors.New("cannot register a worker after the manager has started or stopped")
	}
	if _, exists := m.workers[operandType]; exists {
		return fmt.Errorf("worker already registered for %s", operandType)
	}
	m.workers[operandType] = w
	return nil
}

// Start launches every registered worker and returns without waiting for reconciliation.
func (m *WorkerManager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started || m.stopped {
		return errors.New("worker manager has already started or stopped")
	}
	if len(m.workers) == 0 {
		return errors.New("no workers registered")
	}
	if m.spec.MaxConcurrentReconciles < 1 {
		return errors.New("max concurrent reconciles must be positive")
	}
	if m.spec.Logger == nil {
		return errors.New("worker manager logger is required")
	}

	runCtx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.started = true
	for operandType, w := range m.workers {
		m.wait.Add(1)
		go func() {
			defer m.wait.Done()
			m.runWorker(runCtx, operandType, w)
		}()
	}
	return nil
}

func (m *WorkerManager) Find(operand worker.Operand) worker.Worker {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.workers[reflect.TypeOf(operand)]
}

func (m *WorkerManager) Enqueue(operand worker.Operand) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.stopped {
		return errors.New("worker manager is stopped")
	}
	w, exists := m.workers[reflect.TypeOf(operand)]
	if !exists {
		return fmt.Errorf("no worker registered for operand %T", operand)
	}
	if w.WorkQueue().ShuttingDown() {
		return errors.New("worker queue is stopped")
	}
	w.EnqueueNow(operand)
	return nil
}

func (m *WorkerManager) EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error {
	w := m.Find(operand)
	if w == nil {
		return fmt.Errorf("no worker registered for operand %T", operand)
	}
	if w.WorkQueue().ShuttingDown() {
		return errors.New("worker queue is stopped")
	}

	db.OnPostCommit(ctx, func() {
		if err := m.Enqueue(operand); err != nil {
			m.spec.Logger.WithField("worker", w.Name()).Error(ctx, "enqueue after commit failed: %v", err)
		}
	})
	return nil
}

func (m *WorkerManager) EnqueueAfter(operand worker.Operand, after time.Duration) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.stopped {
		return errors.New("worker manager is stopped")
	}
	w, exists := m.workers[reflect.TypeOf(operand)]
	if !exists {
		return fmt.Errorf("no worker registered for operand %T", operand)
	}
	if w.WorkQueue().ShuttingDown() {
		return errors.New("worker queue is stopped")
	}
	w.EnqueueAfter(operand, after)
	return nil
}

// Stop cancels relists, shuts down queues, and waits for consumers to exit.
func (m *WorkerManager) Stop() {
	m.mu.Lock()
	if !m.stopped {
		m.stopped = true
		if m.cancel != nil {
			m.cancel()
		}
		for _, w := range m.workers {
			w.WorkQueue().ShutDown()
		}
	}
	m.mu.Unlock()
	m.wait.Wait()
}

func (m *WorkerManager) runWorker(ctx context.Context, operandType reflect.Type, w worker.Worker) {
	queue := w.WorkQueue()
	unregisterQueueShutdown := context.AfterFunc(ctx, queue.ShutDown)
	defer unregisterQueueShutdown()

	// enqueue the worker's inputs once at the start, required during restarts.
	relistOnStartUpDone := make(chan struct{})
	go func() {
		defer close(relistOnStartUpDone)
		m.enqueueInputs(ctx, operandType, w)
	}()
	var periodicDone chan struct{}
	if periodic, ok := w.(worker.PeriodicReconcilable); ok {
		periodicDone = make(chan struct{})
		go func() {
			defer close(periodicDone)
			// We start the periodic relist after the initial relist is done.
			<-relistOnStartUpDone
			m.relistPeriodically(ctx, operandType, w, periodic.Interval())
		}()
	}

	var consumers sync.WaitGroup
	for range m.spec.MaxConcurrentReconciles {
		consumers.Go(func() {
			for m.processNext(ctx, w) {
			}
		})
	}
	// Wait for all consumers to exit.
	consumers.Wait()
	// Wait for the periodic relist go routine to exit.
	if periodicDone != nil {
		<-periodicDone
	}
	// Wait for the relist on start up go routine to exit.
	<-relistOnStartUpDone
}

func (m *WorkerManager) relistPeriodically(
	ctx context.Context,
	operandType reflect.Type,
	w worker.Worker,
	interval time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.enqueueInputs(ctx, operandType, w)
		}
	}
}

func (m *WorkerManager) enqueueInputs(ctx context.Context, operandType reflect.Type, w worker.Worker) {
	inputs, err := getInputWithRecovery(ctx, w)
	if err != nil {
		m.spec.Logger.WithField("worker", w.Name()).Error(ctx, "worker relist failed: %v", err)
		return
	}
	for _, operand := range inputs {
		if reflect.TypeOf(operand) != operandType {
			m.spec.Logger.WithField("worker", w.Name()).
				Error(ctx, "worker relist returned an unexpected operand type: %T", operand)
			continue
		}
		w.EnqueueNow(operand)
	}
}

func (m *WorkerManager) processNext(ctx context.Context, w worker.Worker) bool {
	queue := w.WorkQueue()
	operand, shutdown := queue.Get()
	if shutdown {
		return false
	}
	defer queue.Done(operand)

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	result, err := executeWithRecovery(workCtx, w, operand)
	switch {
	case err != nil:
		requeues := queue.NumRequeues(operand)
		log := m.spec.Logger.WithFields(map[string]any{
			"worker":   w.Name(),
			"requeues": requeues,
		})
		if requeues < retriesBeforeError && !errors.Is(err, errWorkerPanicked) {
			log.Warn(workCtx, "worker reconcile failed, retrying: %v", err)
		} else {
			log.Error(workCtx, "worker reconcile failed: %v", err)
		}
		queue.AddRateLimited(operand)
	case result.RequeueAfter > 0:
		queue.Forget(operand)
		queue.AddAfter(operand, result.RequeueAfter)
	case result.Requeue:
		queue.AddRateLimited(operand)
	default:
		queue.Forget(operand)
	}
	return true
}

func executeWithRecovery(ctx context.Context, w worker.Worker, operand worker.Operand) (result worker.Result, err error) {
	defer recoverAsError(&err)
	return w.Execute(ctx, operand)
}

func getInputWithRecovery(ctx context.Context, w worker.Worker) (inputs []worker.Operand, err error) {
	defer recoverAsError(&err)
	return w.GetInput(ctx)
}

func recoverAsError(err *error) {
	if recovered := recover(); recovered != nil {
		*err = fmt.Errorf("%w: %v\n%s", errWorkerPanicked, recovered, debug.Stack())
	}
}
