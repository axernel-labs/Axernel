package services_test

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/stream"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("streaming saved run records", func() {
	ctx := context.Background()
	var store *sqlite.Store
	var events *sqlite.RunEventStore
	var audit *sqlite.RunAuditStore
	var runs services.RunService
	var streams services.RunStreamService

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		for _, id := range []string{"run-1", "run-2"} {
			_, _, err := store.Create(ctx, models.Run{ID: id, Status: models.RunStatus{RunAttempt: 2}})
			Expect(err).NotTo(HaveOccurred())
		}
		events = sqlite.NewRunEventStore(store)
		audit = sqlite.NewRunAuditStore(store)
		runs = services.NewRunService(services.RunServiceSpec{Runs: store})
		streams = services.NewRunStreamService(services.RunStreamServiceSpec{Runs: store, Events: events, Audit: audit})
	})

	It("replays multiple event pages with database cursors and original attempt sequences", func(ctx SpecContext) {
		Expect(
			events.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "run-2"}}),
		).To(Succeed())
		for i := range 102 {
			Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID: "run-1", RunAttempt: i/51 + 1, Sequence: uint64(i%51 + 1), Type: models.RunnerEventAssistantMessage,
			}})).To(Succeed())
		}
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		var received []stream.Record[models.RunnerEventRecord]
		Expect(streams.StreamEvents(ctx, "run-1", 2, func(record stream.Record[models.RunnerEventRecord]) error {
			received = append(received, record)
			return nil
		})).To(Succeed())
		Expect(received).To(HaveLen(101))
		for i, record := range received {
			Expect(record.Cursor).To(Equal(int64(i + 3)))
			envelope := record.Value.Envelope()
			Expect(envelope.RunID).To(Equal("run-1"))
			Expect(envelope.RunAttempt).To(Equal((i+1)/51 + 1))
			Expect(envelope.Sequence).To(Equal(uint64((i+1)%51 + 1)))
		}
	}, SpecTimeout(5*time.Second))

	It("replays audit records after the cursor without exposing another run", func(ctx SpecContext) {
		input := "redacted tool input"
		truncated := false
		for _, record := range []models.RunnerAuditRecord{
			{RunID: "run-1", RunAttempt: 1, Sequence: 1, Type: models.RunnerAuditToolInput},
			{RunID: "run-2", RunAttempt: 1, Sequence: 1, Type: models.RunnerAuditToolInput},
			{
				RunID: "run-1", RunAttempt: 2, Sequence: 1, Type: models.RunnerAuditToolInput,
				Payload: models.RunnerAuditPayload{Text: &input, Truncated: &truncated},
			},
		} {
			Expect(audit.AppendAudit(ctx, record)).To(Succeed())
		}
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		var received []stream.Record[models.RunnerAuditRecord]
		Expect(streams.StreamAudit(ctx, "run-1", 1, func(record stream.Record[models.RunnerAuditRecord]) error {
			received = append(received, record)
			return nil
		})).To(Succeed())
		Expect(received).To(HaveLen(1))
		Expect(received[0].Cursor).To(Equal(int64(3)))
		Expect(received[0].Value.RunID).To(Equal("run-1"))
		Expect(received[0].Value.RunAttempt).To(Equal(2))
		Expect(received[0].Value.Sequence).To(Equal(uint64(1)))
		Expect(received[0].Value.Payload.Text).To(HaveValue(Equal(input)))
	}, SpecTimeout(5*time.Second))

	It("keeps following across retries and ends when current-attempt execution completes", func(ctx SpecContext) {
		callerCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		Expect(events.AppendEvent(ctx, models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID:      "run-1",
				RunAttempt: 1,
				Sequence:   5,
				Type:       models.RunnerEventExecutionFinished,
			},
			Status: models.RunnerExecutionCompleted,
		})).To(Succeed())
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 1)).To(Succeed())
		Expect(runs.RecordExecutionCompleted(ctx, "run-1", 1)).To(Succeed())
		received := make(chan stream.Record[models.RunnerEventRecord], 3)
		done := make(chan error, 1)
		go func() {
			done <- streams.StreamEvents(callerCtx, "run-1", 0, func(record stream.Record[models.RunnerEventRecord]) error {
				received <- record
				return nil
			})
		}()
		var first stream.Record[models.RunnerEventRecord]
		Eventually(received).Should(Receive(&first))
		Expect(first.Value.Envelope().Type).To(Equal(models.RunnerEventExecutionFinished))
		Consistently(done, 100*time.Millisecond).ShouldNot(Receive())

		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID:      "run-1",
				RunAttempt: 2,
				Sequence:   1,
				Type:       models.RunnerEventExecutionStarted,
			},
		})).To(Succeed())
		var next stream.Record[models.RunnerEventRecord]
		Eventually(received).Should(Receive(&next))
		Expect(next.Cursor).To(BeNumerically(">", first.Cursor))
		Expect(next.Value.Envelope().RunAttempt).To(Equal(2))
		Expect(events.AppendEvent(ctx, models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID:      "run-1",
				RunAttempt: 2,
				Sequence:   2,
				Type:       models.RunnerEventExecutionFinished,
			},
			Status: models.RunnerExecutionCompleted,
		})).To(Succeed())
		Expect(runs.RecordCheckpointNotReady(ctx, "run-1", 2, models.RunCheckpointCapturingReason, "Capturing.")).To(Succeed())
		var finished stream.Record[models.RunnerEventRecord]
		Eventually(received).Should(Receive(&finished))
		Expect(finished.Value.Envelope().Type).To(Equal(models.RunnerEventExecutionFinished))
		Consistently(done, 100*time.Millisecond).ShouldNot(Receive())
		Expect(runs.RecordExecutionCompleted(ctx, "run-1", 2)).To(Succeed())
		Eventually(done).Should(Receive(BeNil()))
		saved, err := runs.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
	}, SpecTimeout(5*time.Second))

	It("follows newly saved audit records and drains them before returning", func(ctx SpecContext) {
		callerCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		Expect(
			audit.AppendAudit(
				ctx,
				models.RunnerAuditRecord{RunID: "run-1", RunAttempt: 2, Sequence: 1, Type: models.RunnerAuditToolInput},
			),
		).To(Succeed())
		received := make(chan stream.Record[models.RunnerAuditRecord], 2)
		done := make(chan error, 1)
		go func() {
			done <- streams.StreamAudit(callerCtx, "run-1", 0, func(record stream.Record[models.RunnerAuditRecord]) error {
				received <- record
				return nil
			})
		}()
		Eventually(received).Should(Receive())
		Consistently(done, 100*time.Millisecond).ShouldNot(Receive())
		Expect(
			audit.AppendAudit(
				ctx,
				models.RunnerAuditRecord{RunID: "run-1", RunAttempt: 2, Sequence: 2, Type: models.RunnerAuditToolOutput},
			),
		).To(Succeed())
		Expect(runs.RecordExecutionCompleted(ctx, "run-1", 2)).To(Succeed())
		var last stream.Record[models.RunnerAuditRecord]
		Eventually(received).Should(Receive(&last))
		Expect(last.Cursor).To(Equal(int64(2)))
		Expect(last.Value.Type).To(Equal(models.RunnerAuditToolOutput))
		Eventually(done).Should(Receive(BeNil()))
		saved, err := runs.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
	}, SpecTimeout(5*time.Second))

	It("returns missing-run errors from either stream", func() {
		Expect(
			streams.StreamEvents(ctx, "missing", 0, func(stream.Record[models.RunnerEventRecord]) error { return nil }),
		).To(MatchError(stores.ErrNotFound))
		Expect(
			streams.StreamAudit(ctx, "missing", 0, func(stream.Record[models.RunnerAuditRecord]) error { return nil }),
		).To(MatchError(stores.ErrNotFound))
	})

	It("propagates storage failures from either stream", func() {
		Expect(store.Close()).To(Succeed())
		Expect(
			streams.StreamEvents(ctx, "run-1", 0, func(stream.Record[models.RunnerEventRecord]) error { return nil }),
		).To(HaveOccurred())
		Expect(
			streams.StreamAudit(ctx, "run-1", 0, func(stream.Record[models.RunnerAuditRecord]) error { return nil }),
		).To(HaveOccurred())
	})

	It("propagates send failures without completing the run", func() {
		Expect(
			events.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "run-1"}}),
		).To(Succeed())
		failure := errors.New("consumer disconnected")
		Expect(
			streams.StreamEvents(ctx, "run-1", 0, func(stream.Record[models.RunnerEventRecord]) error { return failure }),
		).To(MatchError(failure))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
	})
})
