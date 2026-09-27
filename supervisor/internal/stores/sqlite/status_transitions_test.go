package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("recording runner startup", func() {
	var (
		ctx     context.Context
		store   *Store
		service services.RunService
		started time.Time
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		store, err = Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		service = services.NewRunService(store)
		started = time.Date(2026, 9, 27, 8, 0, 0, 123, time.UTC)
	})

	createRun := func(sessionID *string) {
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Spec: models.RunSpec{SessionID: sessionID},
			Status: models.RunStatus{Phase: models.RunPreparing},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
	}

	It("records the session before marking the run running", func() {
		createRun(nil)
		Expect(service.RecordSessionReady(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())

		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Phase).To(Equal(models.RunRunning))
		Expect(run.Status.SessionID).NotTo(BeNil())
		Expect(*run.Status.SessionID).To(Equal("session-1"))
		Expect(run.Status.StartedAt).NotTo(BeNil())
		Expect(*run.Status.StartedAt).To(BeTemporally("==", started))
	})

	It("accepts duplicate startup events without changing the recorded values", func() {
		createRun(nil)
		Expect(service.RecordSessionReady(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())
		Expect(service.RecordSessionReady(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())

		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Phase).To(Equal(models.RunRunning))
		Expect(run.Status.SessionID).NotTo(BeNil())
		Expect(*run.Status.SessionID).To(Equal("session-1"))
		Expect(run.Status.StartedAt).NotTo(BeNil())
		Expect(*run.Status.StartedAt).To(BeTemporally("==", started))
	})

	It("rejects out-of-order or conflicting startup events", func() {
		createRun(nil)
		Expect(errors.Is(service.RecordExecutionStarted(ctx, "run-1", started), stores.ErrInvalidTransition)).To(BeTrue())
		Expect(service.RecordSessionReady(ctx, "run-1", "session-1")).To(Succeed())
		Expect(errors.Is(service.RecordSessionReady(ctx, "run-1", "session-2"), stores.ErrInvalidTransition)).To(BeTrue())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())
		Expect(errors.Is(service.RecordExecutionStarted(ctx, "run-1", started.Add(time.Second)), stores.ErrInvalidTransition)).To(BeTrue())
	})

	It("rejects a session ID that differs from the explicit resume ID", func() {
		resumeID := "session-expected"
		createRun(&resumeID)
		Expect(errors.Is(service.RecordSessionReady(ctx, "run-1", "session-other"), services.ErrSessionMismatch)).To(BeTrue())
		Expect(service.RecordSessionReady(ctx, "run-1", resumeID)).To(Succeed())
	})

	It("distinguishes an unknown run from an invalid transition", func() {
		Expect(errors.Is(service.RecordSessionReady(ctx, "missing", "session-1"), stores.ErrNotFound)).To(BeTrue())
		Expect(errors.Is(service.RecordExecutionStarted(ctx, "missing", started), stores.ErrNotFound)).To(BeTrue())
	})
})
