package workermanager

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type runOperand struct {
	ID string
}

type otherOperand struct {
	ID string
}

type testWorker struct {
	worker.BaseWorker
	inputs   []worker.Operand
	getInput func(context.Context) ([]worker.Operand, error)
	execute  func(context.Context, worker.Operand) (worker.Result, error)
}

func (w *testWorker) GetInput(ctx context.Context) ([]worker.Operand, error) {
	if w.getInput != nil {
		return w.getInput(ctx)
	}
	return w.inputs, nil
}

func (w *testWorker) Execute(ctx context.Context, operand worker.Operand) (worker.Result, error) {
	return w.execute(ctx, operand)
}

type periodicTestWorker struct {
	*testWorker
	interval time.Duration
}

func (w *periodicTestWorker) Interval() time.Duration {
	return w.interval
}

func newTestManager() *WorkerManager {
	return NewWorkerManager(WorkerManagerSpec{
		MaxConcurrentReconciles: 1,
		Logger:                  logger.NewLoggerWithWriter(io.Discard),
	})
}

func TestWorkerManager(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Worker Manager")
}

var _ = Describe("worker manager", func() {
	var w *testWorker
	var operand runOperand

	BeforeEach(func() {
		w = &testWorker{BaseWorker: worker.NewBaseWorker("test")}
		DeferCleanup(w.WorkQueue().ShutDown)
		operand = runOperand{ID: "run-1"}
	})

	It("forgets a successfully reconciled operand", func() {
		var executed worker.Operand
		w.execute = func(_ context.Context, got worker.Operand) (worker.Result, error) {
			executed = got
			return worker.Result{}, nil
		}
		w.EnqueueNow(operand)

		Expect(newTestManager().processNext(context.Background(), w)).To(BeTrue())
		Expect(executed).To(Equal(operand))
		Expect(w.WorkQueue().Len()).To(Equal(0))
		Expect(w.WorkQueue().NumRequeues(operand)).To(Equal(0))
	})

	It("rate-limits an execution error", func() {
		w.execute = func(context.Context, worker.Operand) (worker.Result, error) {
			return worker.Result{}, errors.New("temporary failure")
		}
		w.EnqueueNow(operand)

		Expect(newTestManager().processNext(context.Background(), w)).To(BeTrue())
		Expect(w.WorkQueue().NumRequeues(operand)).To(Equal(1))
		Eventually(w.WorkQueue().Len, time.Second).Should(Equal(1))
	})

	It("forgets the rate limit before a requested delayed retry", func() {
		w.execute = func(context.Context, worker.Operand) (worker.Result, error) {
			return worker.Result{RequeueAfter: time.Millisecond}, nil
		}
		w.EnqueueNow(operand)

		Expect(newTestManager().processNext(context.Background(), w)).To(BeTrue())
		Expect(w.WorkQueue().NumRequeues(operand)).To(Equal(0))
		Eventually(w.WorkQueue().Len, time.Second).Should(Equal(1))
	})

	It("starts every registered worker and routes operands by type", func() {
		other := &testWorker{BaseWorker: worker.NewBaseWorker("other")}
		DeferCleanup(other.WorkQueue().ShutDown)
		firstCalls := make(chan worker.Operand, 1)
		otherCalls := make(chan worker.Operand, 1)
		w.inputs = []worker.Operand{operand}
		w.execute = func(_ context.Context, got worker.Operand) (worker.Result, error) {
			firstCalls <- got
			return worker.Result{}, nil
		}
		other.execute = func(_ context.Context, got worker.Operand) (worker.Result, error) {
			otherCalls <- got
			return worker.Result{}, nil
		}

		manager := newTestManager()
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		Expect(manager.RegisterWorker(other, otherOperand{})).To(Succeed())
		Expect(manager.Find(operand)).To(BeIdenticalTo(w))
		DeferCleanup(manager.Stop)
		Expect(manager.Start()).To(Succeed())

		Eventually(firstCalls, time.Second).Should(Receive(Equal(operand)))
		second := otherOperand{ID: "other-1"}
		Expect(manager.Enqueue(second)).To(Succeed())
		Eventually(otherCalls, time.Second).Should(Receive(Equal(second)))
		third := otherOperand{ID: "other-2"}
		Expect(manager.EnqueueAfter(third, time.Millisecond)).To(Succeed())
		Eventually(otherCalls, time.Second).Should(Receive(Equal(third)))
	})

	It("rejects operands that cannot safely key a queue", func() {
		manager := newTestManager()
		Expect(manager.RegisterWorker(w, &runOperand{})).To(MatchError(ContainSubstring("comparable value type")))
		Expect(manager.RegisterWorker(w, struct{ IDs []string }{})).To(MatchError(ContainSubstring("comparable value type")))
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		Expect(manager.RegisterWorker(w, runOperand{})).To(MatchError(ContainSubstring("already registered")))
	})

	It("rejects startup without a registered worker", func() {
		Expect(newTestManager().Start()).To(MatchError("no workers registered"))
	})

	It("requires a positive consumer count", func() {
		manager := NewWorkerManager(WorkerManagerSpec{
			Logger: logger.NewLoggerWithWriter(io.Discard),
		})
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		Expect(manager.Start()).To(MatchError("max concurrent reconciles must be positive"))
	})

	It("requires an injected logger", func() {
		manager := NewWorkerManager(WorkerManagerSpec{MaxConcurrentReconciles: 1})
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		Expect(manager.Start()).To(MatchError("worker manager logger is required"))
	})

	It("uses a fresh context for each reconciliation", func() {
		contexts := make(chan context.Context, 2)
		w.execute = func(ctx context.Context, _ worker.Operand) (worker.Result, error) {
			contexts <- ctx
			return worker.Result{}, nil
		}
		manager := newTestManager()
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		DeferCleanup(manager.Stop)
		Expect(manager.Start()).To(Succeed())
		Expect(manager.Enqueue(runOperand{ID: "first"})).To(Succeed())
		Expect(manager.Enqueue(runOperand{ID: "second"})).To(Succeed())

		var first, second context.Context
		Eventually(contexts, time.Second).Should(Receive(&first))
		Eventually(contexts, time.Second).Should(Receive(&second))
		Expect(first).NotTo(BeIdenticalTo(second))
		Eventually(first.Done(), time.Second).Should(BeClosed())
		Eventually(second.Done(), time.Second).Should(BeClosed())
	})

	It("cancels an active reconciliation when stopped", func() {
		started := make(chan context.Context, 1)
		w.execute = func(ctx context.Context, _ worker.Operand) (worker.Result, error) {
			started <- ctx
			<-ctx.Done()
			return worker.Result{}, ctx.Err()
		}
		manager := newTestManager()
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		DeferCleanup(manager.Stop)
		Expect(manager.Start()).To(Succeed())
		Expect(manager.Enqueue(operand)).To(Succeed())

		var workCtx context.Context
		Eventually(started, time.Second).Should(Receive(&workCtx))
		stopped := make(chan struct{})
		go func() {
			manager.Stop()
			close(stopped)
		}()
		Eventually(stopped, time.Second).Should(BeClosed())
		Expect(workCtx.Err()).To(Equal(context.Canceled))
		Expect(manager.Enqueue(operand)).To(MatchError("worker manager is stopped"))
	})

	It("retries a failed relist on a periodic tick", func() {
		var logs bytes.Buffer
		var relists atomic.Int32
		relistContexts := make(chan context.Context, 2)
		w.getInput = func(ctx context.Context) ([]worker.Operand, error) {
			select {
			case relistContexts <- ctx:
			default:
			}
			if relists.Add(1) == 1 {
				return nil, errors.New("temporary relist failure")
			}
			return []worker.Operand{operand}, nil
		}
		processed := make(chan worker.Operand, 1)
		w.execute = func(_ context.Context, got worker.Operand) (worker.Result, error) {
			select {
			case processed <- got:
			default:
			}
			return worker.Result{}, nil
		}
		periodic := &periodicTestWorker{testWorker: w, interval: 10 * time.Millisecond}
		manager := NewWorkerManager(WorkerManagerSpec{
			MaxConcurrentReconciles: 1,
			Logger:                  logger.NewLoggerWithWriter(&logs),
		})
		Expect(manager.RegisterWorker(periodic, runOperand{})).To(Succeed())
		DeferCleanup(manager.Stop)
		Expect(manager.Start()).To(Succeed())

		Eventually(processed, time.Second).Should(Receive(Equal(operand)))
		Expect(relists.Load()).To(BeNumerically(">=", 2))
		manager.Stop()
		Expect(logs.String()).To(ContainSubstring("temporary relist failure"))
		first, second := <-relistContexts, <-relistContexts
		Expect(first.Err()).To(Equal(context.Canceled))
		Expect(second.Err()).To(Equal(context.Canceled))
	})

	It("uses the configured consumer count", func() {
		started := make(chan worker.Operand, 2)
		release := make(chan struct{})
		w.execute = func(_ context.Context, got worker.Operand) (worker.Result, error) {
			started <- got
			<-release
			return worker.Result{}, nil
		}
		manager := NewWorkerManager(WorkerManagerSpec{
			MaxConcurrentReconciles: 2,
			Logger:                  logger.NewLoggerWithWriter(io.Discard),
		})
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		DeferCleanup(func() {
			close(release)
			manager.Stop()
		})
		Expect(manager.Start()).To(Succeed())
		Expect(manager.Enqueue(runOperand{ID: "first"})).To(Succeed())
		Expect(manager.Enqueue(runOperand{ID: "second"})).To(Succeed())

		Eventually(started, time.Second).Should(Receive())
		Eventually(started, time.Second).Should(Receive())
	})

	DescribeTable("logs a failure by how often it has been retried",
		func(earlierFailures int, level string) {
			var logs bytes.Buffer
			w.execute = func(context.Context, worker.Operand) (worker.Result, error) {
				return worker.Result{}, errors.New("sandbox is not listening")
			}
			manager := NewWorkerManager(WorkerManagerSpec{
				MaxConcurrentReconciles: 1,
				Logger:                  logger.NewLoggerWithWriter(&logs),
			})
			for range earlierFailures {
				w.WorkQueue().AddRateLimited(operand)
			}
			w.EnqueueNow(operand)

			Expect(manager.processNext(context.Background(), w)).To(BeTrue())
			Expect(logs.String()).To(ContainSubstring(`"level":"` + level + `"`))
		},
		Entry("a first failure is a warning", 0, "warning"),
		Entry("a failure that keeps coming back is an error", retriesBeforeError, "error"),
	)

	It("logs a panic as an error the first time", func() {
		var logs bytes.Buffer
		w.execute = func(context.Context, worker.Operand) (worker.Result, error) {
			panic("nil map")
		}
		manager := NewWorkerManager(WorkerManagerSpec{
			MaxConcurrentReconciles: 1,
			Logger:                  logger.NewLoggerWithWriter(&logs),
		})
		w.EnqueueNow(operand)

		Expect(manager.processNext(context.Background(), w)).To(BeTrue())
		Expect(logs.String()).To(ContainSubstring(`"level":"error"`))
	})
})

var _ = Describe("enqueue after commit", func() {
	It("enqueues only when commit hooks run", func() {
		manager := newTestManager()
		DeferCleanup(manager.Stop)
		w := &testWorker{BaseWorker: worker.NewBaseWorker("after-commit")}
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		ctx, hooks := db.CtxWithPostCommitHooks(context.Background())
		Expect(manager.EnqueueAfterCommit(ctx, runOperand{ID: "run-1"})).To(Succeed())
		Expect(w.WorkQueue().Len()).To(BeZero())
		hooks.Run()
		Expect(w.WorkQueue().Len()).To(Equal(1))
	})

	It("reports unregistered operands before registering a callback", func() {
		manager := newTestManager()
		DeferCleanup(manager.Stop)
		ctx, hooks := db.CtxWithPostCommitHooks(context.Background())
		Expect(manager.EnqueueAfterCommit(ctx, runOperand{ID: "missing"})).To(HaveOccurred())
		hooks.Run()
	})

	It("logs a shutdown race after commit without failing the callback", func() {
		var logs bytes.Buffer
		manager := NewWorkerManager(WorkerManagerSpec{
			MaxConcurrentReconciles: 1,
			Logger:                  logger.NewLoggerWithWriter(&logs),
		})
		w := &testWorker{BaseWorker: worker.NewBaseWorker("after-commit")}
		Expect(manager.RegisterWorker(w, runOperand{})).To(Succeed())
		ctx, hooks := db.CtxWithPostCommitHooks(context.Background())
		Expect(manager.EnqueueAfterCommit(ctx, runOperand{ID: "run-1"})).To(Succeed())
		manager.Stop()
		hooks.Run()
		Expect(w.WorkQueue().Len()).To(BeZero())
		Expect(logs.String()).To(ContainSubstring("enqueue after commit failed"))
	})
})
