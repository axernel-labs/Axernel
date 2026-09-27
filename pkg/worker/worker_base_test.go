package worker

import (
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type testOperand struct {
	ID string
}

func TestWorker(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Worker Queue")
}

var _ = Describe("BaseWorker", func() {
	It("enqueues a comparable operand only once", func() {
		worker := NewBaseWorker("test")
		queue := worker.WorkQueue()
		DeferCleanup(queue.ShutDown)

		want := testOperand{ID: "run-1"}
		worker.EnqueueNow(want)
		worker.EnqueueNow(want)

		got, shutdown := queue.Get()
		Expect(shutdown).To(BeFalse())
		Expect(got).To(Equal(want))
		queue.Done(got)
		Expect(queue.Len()).To(Equal(0))
	})

	It("enqueues an operand after a delay", func() {
		worker := NewBaseWorker("test-delayed")
		queue := worker.WorkQueue()
		DeferCleanup(queue.ShutDown)

		want := testOperand{ID: "run-2"}
		worker.EnqueueAfter(want, time.Millisecond)
		Eventually(queue.Len, time.Second).Should(Equal(1))

		got, shutdown := queue.Get()
		Expect(shutdown).To(BeFalse())
		Expect(got).To(Equal(want))
		queue.Done(got)
	})
})
