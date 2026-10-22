package services_test

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("recording checkpoint progress", func() {
	var store *sqlite.Store
	var service services.RunService
	var original models.RunStatus
	ctx := context.Background()
	checkpoint := models.RunCheckpoint{Path: "/axernel/state/checkpoints/run-1.tar.gz", SizeBytes: 48210}

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		service = services.NewRunService(services.RunServiceSpec{Runs: store})
		sessionID := "session-1"
		startedAt := time.Date(2026, 10, 4, 15, 0, 0, 0, time.UTC)
		original = models.RunStatus{
			RunAttempt: 2, SubmissionAttempts: 1, SessionID: &sessionID, StartedAt: &startedAt,
			Conditions: []models.RunCondition{{
				Type: models.RunExecutionStartedCondition, Status: models.RunConditionTrue,
				ObservedRunAttempt: 2, LastTransitionTime: startedAt,
				Reason: "ExecutionStarted", Message: "Runner started.",
			}},
		}
		_, _, err = store.Create(ctx, models.Run{ID: "run-1", Status: original})
		Expect(err).NotTo(HaveOccurred())
	})

	It("records pending, capturing, and failure reasons without completing the run", func() {
		var transitionTime time.Time
		for _, reason := range []string{
			models.RunCheckpointPendingReason,
			models.RunCheckpointCapturingReason,
			models.RunCheckpointCaptureFailedReason,
		} {
			Expect(service.RecordCheckpointNotReady(ctx, "run-1", 2, reason, "Capture not ready.")).To(Succeed())
			run, err := store.Get(ctx, "run-1")
			Expect(err).NotTo(HaveOccurred())
			condition := models.FindStatusCondition(run.Status.Conditions, models.RunCheckpointReadyCondition)
			Expect(condition).NotTo(BeNil())
			Expect(condition.Status).To(Equal(models.RunConditionFalse))
			Expect(condition.Reason).To(Equal(reason))
			Expect(condition.Message).To(Equal("Capture not ready."))
			Expect(condition.ObservedRunAttempt).To(Equal(2))
			if transitionTime.IsZero() {
				transitionTime = condition.LastTransitionTime
			}
			Expect(condition.LastTransitionTime).To(Equal(transitionTime))
			Expect(run.Status.Checkpoint).To(BeNil())
			Expect(run.Status.Failure).To(BeNil())
			Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
			Expect(run.Status.Conditions).To(HaveLen(2))
		}
	})

	It("saves checkpoint metadata and readiness while preserving other status fields", func() {
		Expect(service.RecordCheckpointNotReady(ctx, "run-1", 2, models.RunCheckpointCapturingReason, "Capturing.")).To(Succeed())
		Expect(service.RecordCheckpointReady(ctx, "run-1", 2, checkpoint)).To(Succeed())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Checkpoint).To(Equal(&checkpoint))
		Expect(run.Status.IsConditionTrue(models.RunCheckpointReadyCondition)).To(BeTrue())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
		Expect(run.Status.SessionID).To(Equal(original.SessionID))
		Expect(run.Status.StartedAt).To(Equal(original.StartedAt))
		Expect(run.Status.SubmissionAttempts).To(Equal(original.SubmissionAttempts))
		Expect(run.Status.Conditions[0]).To(Equal(original.Conditions[0]))
		condition := models.FindStatusCondition(run.Status.Conditions, models.RunCheckpointReadyCondition)
		Expect(condition.Reason).To(Equal(models.RunCheckpointCapturedReason))
		transitionTime := condition.LastTransitionTime

		Expect(service.RecordCheckpointReady(ctx, "run-1", 2, checkpoint)).To(Succeed())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions).To(HaveLen(2))
		Expect(
			models.FindStatusCondition(run.Status.Conditions, models.RunCheckpointReadyCondition).LastTransitionTime,
		).To(Equal(transitionTime))

		Expect(service.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Checkpoint).To(Equal(&checkpoint))
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
	})

	It("propagates persistence errors", func() {
		Expect(errors.Is(service.RecordCheckpointReady(ctx, "missing", 1, checkpoint), stores.ErrNotFound)).To(BeTrue())
		Expect(
			errors.Is(
				service.RecordCheckpointNotReady(ctx, "missing", 1, models.RunCheckpointPendingReason, "Pending."),
				stores.ErrNotFound,
			),
		).To(BeTrue())
	})
})
