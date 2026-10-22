package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/worker/workermanager"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStore(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor SQLite Stores")
}

var _ = Describe("storing run status", func() {
	It("keeps typed status as JSON and preserves it on identical create", func() {
		ctx := context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)

		rows, err := store.db.QueryContext(ctx, "PRAGMA table_info(runs)")
		Expect(err).NotTo(HaveOccurred())
		var columns []string
		for rows.Next() {
			var position, required, primaryKey int
			var name, dataType string
			var defaultValue *string
			Expect(rows.Scan(&position, &name, &dataType, &required, &defaultValue, &primaryKey)).To(Succeed())
			columns = append(columns, name)
		}
		Expect(rows.Err()).NotTo(HaveOccurred())
		Expect(rows.Close()).To(Succeed())
		Expect(columns).To(Equal([]string{"id", "spec", "status"}))

		sessionID := "session-1"
		input := models.Run{
			ID: "run-1", Spec: models.RunSpec{},
			Status: models.RunStatus{SessionID: &sessionID},
		}
		run, created, err := store.Create(ctx, input)
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		Expect(run.ID).To(Equal(input.ID))
		Expect(run.Status).To(Equal(input.Status))

		var statusJSON []byte
		Expect(store.db.QueryRowContext(ctx, "SELECT status FROM runs WHERE id = ?", "run-1").Scan(&statusJSON)).To(Succeed())
		var status models.RunStatus
		Expect(json.Unmarshal(statusJSON, &status)).To(Succeed())
		Expect(status).To(Equal(input.Status))
		var storedFields map[string]json.RawMessage
		Expect(json.Unmarshal(statusJSON, &storedFields)).To(Succeed())
		Expect(storedFields).NotTo(HaveKey("phase"))

		retry := input
		retry.Status = models.RunStatus{}
		stored, created, err := store.Create(ctx, retry)
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeFalse())
		Expect(stored.ID).To(Equal(input.ID))
		Expect(stored.Status).To(Equal(input.Status))
	})
})

var _ = Describe("listing runs for reconciliation", func() {
	It("lists runs until the current attempt has completed, including failures awaiting cleanup", func() {
		ctx := context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)

		statusWith := func(kind models.RunConditionType, value models.RunConditionStatus, attempt int) models.RunStatus {
			return models.RunStatus{RunAttempt: 2, Conditions: []models.RunCondition{
				{Type: kind, Status: value, ObservedRunAttempt: attempt},
			}}
		}
		for _, run := range []models.Run{
			{ID: "z-completed", Status: statusWith(models.RunCompletedCondition, models.RunConditionTrue, 2)},
			{ID: "b-preparing", Status: models.RunStatus{}},
			{ID: "a-running", Status: statusWith(models.RunExecutionStartedCondition, models.RunConditionTrue, 2)},
			{ID: "c-failed", Status: statusWith(models.RunFailedCondition, models.RunConditionTrue, 2)},
			{ID: "d-old-completion", Status: statusWith(models.RunCompletedCondition, models.RunConditionTrue, 1)},
			{ID: "e-not-completed", Status: statusWith(models.RunCompletedCondition, models.RunConditionFalse, 2)},
		} {
			_, created, err := store.Create(ctx, run)
			Expect(err).NotTo(HaveOccurred())
			Expect(created).To(BeTrue())
		}

		ids, err := store.ListUnfinishedRunIDs(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(ids).To(Equal([]string{"a-running", "b-preparing", "c-failed", "d-old-completion", "e-not-completed"}))
	})
})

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
		service = services.NewRunService(
			services.RunServiceSpec{
				Runs:        store,
				Submissions: NewRunSubmissionStore(store),
				Queue:       workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{}),
			},
		)
		started = time.Date(2026, 9, 27, 8, 0, 0, 123, time.UTC)
	})

	createRun := func(sessionID *string) {
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Spec: models.RunSpec{SessionID: sessionID},
			Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
	}

	It("records the session before marking the run running", func() {
		createRun(nil)
		Expect(service.RecordSessionID(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())

		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
		Expect(run.Status.SessionID).NotTo(BeNil())
		Expect(*run.Status.SessionID).To(Equal("session-1"))
		Expect(run.Status.StartedAt).NotTo(BeNil())
		Expect(*run.Status.StartedAt).To(BeTemporally("==", started))
	})

	It("accepts duplicate startup events without changing the recorded values", func() {
		createRun(nil)
		Expect(service.RecordSessionID(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())
		Expect(service.RecordSessionID(ctx, "run-1", "session-1")).To(Succeed())
		Expect(service.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())

		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
		Expect(run.Status.SessionID).NotTo(BeNil())
		Expect(*run.Status.SessionID).To(Equal("session-1"))
		Expect(run.Status.StartedAt).NotTo(BeNil())
		Expect(*run.Status.StartedAt).To(BeTemporally("==", started))
	})

	It("persists updated startup facts without enforcing phase transitions", func() {
		createRun(nil)
		Expect(store.RecordExecutionStarted(ctx, "run-1", started)).To(Succeed())
		Expect(service.RecordSessionID(ctx, "run-1", "session-1")).To(Succeed())
		Expect(store.RecordSessionID(ctx, "run-1", "session-2")).To(Succeed())
		Expect(store.RecordExecutionStarted(ctx, "run-1", started.Add(time.Second))).To(Succeed())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(*run.Status.SessionID).To(Equal("session-2"))
		Expect(*run.Status.StartedAt).To(BeTemporally("==", started.Add(time.Second)))
	})

	It("rejects a session ID that differs from the explicit resume ID", func() {
		resumeID := "session-expected"
		createRun(&resumeID)
		Expect(errors.Is(service.RecordSessionID(ctx, "run-1", "session-other"), models.ErrSessionMismatch)).To(BeTrue())
		Expect(service.RecordSessionID(ctx, "run-1", resumeID)).To(Succeed())
	})

	It("reports an unknown run", func() {
		Expect(errors.Is(service.RecordSessionID(ctx, "missing", "session-1"), stores.ErrNotFound)).To(BeTrue())
		Expect(errors.Is(service.RecordExecutionStarted(ctx, "missing", started), stores.ErrNotFound)).To(BeTrue())
	})
})

var _ = Describe("recording an active run's credential wait", func() {
	It("records credential transitions for the sandbox-local run attempt", func() {
		ctx := context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())

		Expect(store.RecordCredentialsUnavailable(ctx, "run-1")).To(Succeed())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(0))
		Expect(run.Status.Conditions).To(HaveLen(1))
		waiting := run.Status.Conditions[0]
		Expect(waiting.Type).To(Equal(models.RunAwaitingCredentialsCondition))
		Expect(waiting.Status).To(Equal(models.RunConditionTrue))
		Expect(waiting.Reason).To(Equal("CredentialsUnavailable"))
		Expect(waiting.Message).NotTo(BeEmpty())
		Expect(waiting.ObservedRunAttempt).To(Equal(0))
		Expect(waiting.LastTransitionTime.IsZero()).To(BeFalse())

		Expect(store.RecordCredentialsUnavailable(ctx, "run-1")).To(Succeed())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions[0].LastTransitionTime).To(Equal(waiting.LastTransitionTime))

		Expect(store.RecordCredentialsAvailable(ctx, "run-1")).To(Succeed())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		ready := run.Status.Conditions[0]
		Expect(ready.Status).To(Equal(models.RunConditionFalse))
		Expect(ready.Reason).To(Equal("CredentialsReceived"))
		Expect(ready.LastTransitionTime).NotTo(Equal(waiting.LastTransitionTime))

		Expect(store.RecordCredentialsAvailable(ctx, "run-1")).To(Succeed())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions[0].LastTransitionTime).To(Equal(ready.LastTransitionTime))

		Expect(store.IncrementRunAttempt(ctx, "run-1")).To(Succeed())
		run, err = store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(1))
		Expect(run.Status.Conditions[0]).To(Equal(ready))
	})
})

var _ = Describe("saving runner streams", func() {
	var (
		ctx   context.Context
		store *Store
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		store, err = Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
	})

	It("saves complete records in separate ordered tables", func() {
		timestamp := time.Date(2026, 9, 27, 8, 0, 0, 0, time.UTC)
		sessionID, mode, text, truncated := "session-1", models.RunnerSessionFresh, "[REDACTED]", false
		toolCallID, toolName := "tool-1", "shell"
		first := models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", RunAttempt: 1, Sequence: 1, Timestamp: timestamp,
				Type: models.RunnerEventSessionReady,
			},
			SessionID: &sessionID, Mode: &mode,
		}
		second := models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", RunAttempt: 1, Sequence: 2, Timestamp: timestamp,
				Type: models.RunnerEventExecutionStarted,
			},
		}
		toolCompleted := models.RunnerToolCompletedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", RunAttempt: 1, Sequence: 3, Timestamp: timestamp,
				Type: models.RunnerEventToolCompleted,
			},
			ToolCallID: toolCallID, ToolName: toolName, Status: models.RunnerToolFailed,
		}
		finished := models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", RunAttempt: 1, Sequence: 4, Timestamp: timestamp,
				Type: models.RunnerEventExecutionFinished,
			},
			SessionID: &sessionID, Status: models.RunnerExecutionCompleted,
		}
		audit := models.RunnerAuditRecord{
			AuditVersion: models.RunnerAuditVersion, RunID: "run-1", RunAttempt: 1, Sequence: 1, Timestamp: timestamp,
			Type: models.RunnerAuditToolInput, ToolCallID: "tool-1", ToolName: "shell",
			Payload: models.RunnerAuditPayload{Text: &text, Truncated: &truncated},
		}
		events := NewRunEventStore(store)
		Expect(events.AppendEvent(ctx, first)).To(Succeed())
		Expect(events.AppendEvent(ctx, second)).To(Succeed())
		Expect(events.AppendEvent(ctx, toolCompleted)).To(Succeed())
		Expect(events.AppendEvent(ctx, finished)).To(Succeed())
		Expect(NewRunAuditStore(store).AppendAudit(ctx, audit)).To(Succeed())
		firstJSON, err := json.Marshal(first)
		Expect(err).NotTo(HaveOccurred())
		secondJSON, err := json.Marshal(second)
		Expect(err).NotTo(HaveOccurred())
		toolCompletedJSON, err := json.Marshal(toolCompleted)
		Expect(err).NotTo(HaveOccurred())
		finishedJSON, err := json.Marshal(finished)
		Expect(err).NotTo(HaveOccurred())
		auditJSON, err := json.Marshal(audit)
		Expect(err).NotTo(HaveOccurred())

		rows, err := store.db.QueryContext(ctx, `SELECT id, record FROM run_events WHERE run_id = ? ORDER BY id`, "run-1")
		Expect(err).NotTo(HaveOccurred())
		defer rows.Close()
		var ids []int64
		var records []string
		for rows.Next() {
			var id int64
			var record []byte
			Expect(rows.Scan(&id, &record)).To(Succeed())
			ids = append(ids, id)
			records = append(records, string(record))
		}
		Expect(rows.Err()).NotTo(HaveOccurred())
		Expect(ids).To(Equal([]int64{1, 2, 3, 4}))
		Expect(records).To(Equal([]string{
			string(firstJSON),
			string(secondJSON),
			string(toolCompletedJSON),
			string(finishedJSON),
		}))
		Expect(records[2]).To(ContainSubstring(`"type":"tool.completed"`))
		Expect(records[2]).To(ContainSubstring(`"status":"failed"`))
		Expect(records[3]).To(ContainSubstring(`"type":"execution.finished"`))
		Expect(records[3]).To(ContainSubstring(`"status":"completed"`))

		var savedAudit []byte
		Expect(
			store.db.QueryRowContext(ctx, `SELECT record FROM run_audit WHERE run_id = ?`, "run-1").Scan(&savedAudit),
		).To(Succeed())
		Expect(string(savedAudit)).To(Equal(string(auditJSON)))
	})

	It("rejects records for an unknown run", func() {
		Expect(
			NewRunEventStore(store).AppendEvent(ctx, models.RunnerProgressEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "missing"},
			}),
		).NotTo(Succeed())
		Expect(NewRunAuditStore(store).AppendAudit(ctx, models.RunnerAuditRecord{RunID: "missing"})).NotTo(Succeed())
	})
})

var _ = Describe("reading saved runner events", func() {
	It("returns the first startup events without changing run status", func() {
		ctx := context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, _, err = store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		events := NewRunEventStore(store)

		ready, err := events.FirstSessionReadyEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(ready).To(BeNil())
		started, err := events.FirstExecutionStartedEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(started).To(BeNil())

		at := time.Date(2026, 9, 28, 8, 0, 0, 0, time.UTC)
		sessionID := "session-1"
		for _, event := range []models.RunnerProgressEvent{
			{
				RunnerEventEnvelope: models.RunnerEventEnvelope{
					RunID: "run-1", RunAttempt: 1, Sequence: 1,
					Timestamp: at,
					Type:      models.RunnerEventAssistantMessage,
				},
			},
			{
				RunnerEventEnvelope: models.RunnerEventEnvelope{
					RunID: "run-1", RunAttempt: 1, Sequence: 2,
					Timestamp: at,
					Type:      models.RunnerEventSessionReady,
				},
				SessionID: &sessionID,
			},
			{
				RunnerEventEnvelope: models.RunnerEventEnvelope{
					RunID: "run-1", RunAttempt: 1, Sequence: 3,
					Timestamp: at.Add(time.Second),
					Type:      models.RunnerEventExecutionStarted,
				},
			},
			{
				RunnerEventEnvelope: models.RunnerEventEnvelope{
					RunID: "run-1", RunAttempt: 1, Sequence: 4,
					Timestamp: at.Add(2 * time.Second),
					Type:      models.RunnerEventSessionReady,
				},
				SessionID: &sessionID,
			},
		} {
			Expect(events.AppendEvent(ctx, event)).To(Succeed())
		}

		ready, err = events.FirstSessionReadyEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(ready.SessionID).NotTo(BeNil())
		Expect(*ready.SessionID).To(Equal(sessionID))
		Expect(ready.Sequence).To(Equal(uint64(2)))
		started, err = events.FirstExecutionStartedEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(started.Sequence).To(Equal(uint64(3)))
		Expect(started.Timestamp).To(BeTemporally("==", at.Add(time.Second)))

		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions).To(BeEmpty())
	})

	It("rejects an event for a run that does not exist", func() {
		ctx := context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		err = NewRunEventStore(store).AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "missing"},
		})
		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("reading a saved terminal event", func() {
	var ctx context.Context
	var events *RunEventStore
	var store *Store

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		store, err = Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		for _, id := range []string{"run-1", "run-2"} {
			_, _, err := store.Create(ctx, models.Run{ID: id})
			Expect(err).NotTo(HaveOccurred())
		}
		events = NewRunEventStore(store)
	})

	It("returns the typed terminal event for only the requested run and attempt", func() {
		sessionID := "session-1"
		expected := models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", RunAttempt: 2,
				Sequence: 3, Timestamp: time.Date(2026, 9, 30, 8, 0, 0, 0, time.UTC),
				Type: models.RunnerEventExecutionFinished,
			},
			SessionID: &sessionID, Status: models.RunnerExecutionFailed,
			Error: &models.RunnerFailure{Code: "STEP_LIMIT_REACHED", Message: "Step limit reached"},
		}
		previousAttempt := expected
		previousAttempt.RunAttempt = 1
		otherRun := expected
		otherRun.RunID = "run-2"
		Expect(events.AppendEvent(ctx, previousAttempt)).To(Succeed())
		Expect(events.AppendEvent(ctx, otherRun)).To(Succeed())
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{
			RunID: "run-1", RunAttempt: 2, Type: models.RunnerEventExecutionStarted,
		}})).To(Succeed())
		Expect(events.AppendEvent(ctx, expected)).To(Succeed())

		event, err := events.ExecutionFinishedEvent(ctx, "run-1", 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(event).To(Equal(&expected))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions).To(BeEmpty())
	})

	It("returns nil when the attempt has only startup events", func() {
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{
			RunID: "run-1", RunAttempt: 2, Type: models.RunnerEventExecutionStarted,
		}})).To(Succeed())
		Expect(events.AppendEvent(ctx, models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				RunID: "run-1", RunAttempt: 1, Type: models.RunnerEventExecutionFinished,
			},
			Status: models.RunnerExecutionCompleted,
		})).To(Succeed())

		event, err := events.ExecutionFinishedEvent(ctx, "run-1", 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(event).To(BeNil())
	})
})

var _ = Describe("storing submissions", func() {
	var ctx context.Context
	var submissions *RunSubmissionStore
	var runStore *Store

	BeforeEach(func() {
		ctx = context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		for _, id := range []string{"run-1", "run-2"} {
			_, _, err := store.Create(ctx, models.Run{ID: id})
			Expect(err).NotTo(HaveOccurred())
		}
		runStore = store
		submissions = NewRunSubmissionStore(store)
	})

	DescribeTable("round-trips an accepted outcome",
		func(outcome models.AcceptedSubmission) {
			saved, err := submissions.Create(ctx, models.RunSubmission{
				RunID: "run-1", RunAttempt: 1,
				Submission: outcome,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(saved.ID).To(BeNumerically(">", 0))
			accepted, err := submissions.Get(ctx, "run-1", 1)
			Expect(err).NotTo(HaveOccurred())
			Expect(accepted).To(Equal(&saved))
		},
		Entry("result", models.AcceptedSubmission{
			Result: &models.AcceptedResult{
				Value:             json.RawMessage(`{"summary":"Done"}`),
				VerifiedArtifacts: []models.VerifiedArtifact{{Name: "report", FileName: "report.md", MediaType: "text/markdown"}},
			},
		}),
		Entry("needs input", models.AcceptedSubmission{
			NeedsInput: &models.NeedsInputSubmission{
				Questions: []models.SubmissionQuestion{{ID: "repository", Prompt: "Which repository?"}},
			},
		}),
		Entry("unable to complete", models.AcceptedSubmission{
			UnableToComplete: &models.UnableToCompleteSubmission{Reason: "The required resource is unavailable."},
		}),
	)

	It("isolates accepted submissions by run and execution", func() {
		for _, key := range []struct {
			runID   string
			attempt int
			reason  string
		}{
			{"run-1", 1, "First execution"},
			{"run-1", 2, "Second execution"},
			{"run-2", 1, "Another run"},
		} {
			saved, err := submissions.Create(ctx, models.RunSubmission{
				RunID: key.runID, RunAttempt: key.attempt,
				Submission: models.AcceptedSubmission{UnableToComplete: &models.UnableToCompleteSubmission{Reason: key.reason}},
			})
			Expect(err).NotTo(HaveOccurred())
			got, err := submissions.Get(ctx, key.runID, key.attempt)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(&saved))
		}
		got, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(got.Submission.UnableToComplete.Reason).To(Equal("First execution"))
	})

	It("allows only one accepted submission per execution", func() {
		row := models.RunSubmission{
			RunID: "run-1", RunAttempt: 1,
			Submission: models.AcceptedSubmission{Result: &models.AcceptedResult{Value: json.RawMessage(`{}`)}},
		}
		_, err := submissions.Create(ctx, row)
		Expect(err).NotTo(HaveOccurred())
		_, err = submissions.Create(ctx, row)
		Expect(err).To(HaveOccurred())
	})

	It("returns nil when no accepted submission was saved", func() {
		got, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(BeNil())
	})

	It("counts submissions in status and resets the count for a new execution", func() {
		Expect(runStore.IncrementRunAttempt(ctx, "run-1")).To(Succeed())
		Expect(runStore.IncrementSubmissionAttempts(ctx, "run-1")).To(Succeed())
		Expect(runStore.IncrementSubmissionAttempts(ctx, "run-1")).To(Succeed())
		run, err := runStore.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(1))
		Expect(run.Status.SubmissionAttempts).To(Equal(2))
		accepted, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted).To(BeNil())
		Expect(runStore.IncrementRunAttempt(ctx, "run-1")).To(Succeed())
		run, err = runStore.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.RunAttempt).To(Equal(2))
		Expect(run.Status.SubmissionAttempts).To(BeZero())
	})
})

var _ = Describe("reading saved stream records after a cursor", func() {
	ctx := context.Background()
	var store *Store
	var events *RunEventStore
	var audits *RunAuditStore

	BeforeEach(func() {
		var err error
		store, err = Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		for _, id := range []string{"run-1", "run-2"} {
			_, _, err := store.Create(ctx, models.Run{ID: id})
			Expect(err).NotTo(HaveOccurred())
		}
		events = NewRunEventStore(store)
		audits = NewRunAuditStore(store)
	})

	It("paginates events across attempts without mixing runs or changing runner sequences", func() {
		for _, envelope := range []models.RunnerEventEnvelope{
			{RunID: "run-1", RunAttempt: 1, Sequence: 1},
			{RunID: "run-2", RunAttempt: 1, Sequence: 1},
			{RunID: "run-1", RunAttempt: 1, Sequence: 2},
			{RunID: "run-1", RunAttempt: 2, Sequence: 1},
		} {
			Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: envelope})).To(Succeed())
		}
		first, err := events.ListAfter(ctx, "run-1", 0, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(first).To(HaveLen(2))
		Expect(first[0].ID).To(Equal(int64(1)))
		Expect(first[1].ID).To(Equal(int64(3)))
		Expect(first[0].Record.Envelope().Sequence).To(Equal(uint64(1)))
		Expect(first[1].Record.Envelope().Sequence).To(Equal(uint64(2)))

		second, err := events.ListAfter(ctx, "run-1", first[1].ID, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(second).To(HaveLen(1))
		Expect(second[0].ID).To(Equal(int64(4)))
		Expect(second[0].Record.Envelope().RunAttempt).To(Equal(2))
		Expect(second[0].Record.Envelope().Sequence).To(Equal(uint64(1)))
		Expect(events.ListAfter(ctx, "run-1", second[0].ID, 2)).To(BeEmpty())
	})

	It("paginates audit records across attempts without mixing runs or changing runner sequences", func() {
		for _, record := range []models.RunnerAuditRecord{
			{RunID: "run-1", RunAttempt: 1, Sequence: 1},
			{RunID: "run-2", RunAttempt: 1, Sequence: 1},
			{RunID: "run-1", RunAttempt: 1, Sequence: 2},
			{RunID: "run-1", RunAttempt: 2, Sequence: 1},
		} {
			Expect(audits.AppendAudit(ctx, record)).To(Succeed())
		}
		first, err := audits.ListAfter(ctx, "run-1", 0, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(first).To(HaveLen(2))
		Expect(first[0].ID).To(Equal(int64(1)))
		Expect(first[1].ID).To(Equal(int64(3)))
		Expect(first[0].Record.Sequence).To(Equal(uint64(1)))
		Expect(first[1].Record.Sequence).To(Equal(uint64(2)))

		second, err := audits.ListAfter(ctx, "run-1", first[1].ID, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(second).To(HaveLen(1))
		Expect(second[0].ID).To(Equal(int64(4)))
		Expect(second[0].Record.RunAttempt).To(Equal(2))
		Expect(second[0].Record.Sequence).To(Equal(uint64(1)))
		Expect(audits.ListAfter(ctx, "run-1", second[0].ID, 2)).To(BeEmpty())
	})

	It("preserves each concrete event type and its fields", func() {
		sessionID := "session-1"
		mode := models.RunnerSessionFresh
		text := "Completed analysis."
		truncated := false
		records := []models.RunnerEventRecord{
			&models.RunnerProgressEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventSessionReady, RunID: "run-1"},
				SessionID:           &sessionID, Mode: &mode,
			},
			&models.RunnerProgressEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventAssistantMessage, RunID: "run-1"},
				Text:                &text, Truncated: &truncated,
			},
			&models.RunnerToolCompletedEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventToolCompleted, RunID: "run-1"},
				ToolCallID:          "call-1", ToolName: "shell", Status: models.RunnerToolFailed,
			},
			&models.RunnerExecutionFinishedEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventExecutionFinished, RunID: "run-1"},
				Status:              models.RunnerExecutionFailed,
				Error:               &models.RunnerFailure{Code: "STEP_LIMIT_REACHED", Message: "Step limit reached."},
			},
		}
		for _, record := range records {
			Expect(events.AppendEvent(ctx, record)).To(Succeed())
		}
		saved, err := events.ListAfter(ctx, "run-1", 0, 100)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(HaveLen(len(records)))
		for i, row := range saved {
			Expect(row.Record).To(Equal(records[i]))
		}
	})

	It("preserves audit payloads and envelope fields", func() {
		text := "Authorization: [REDACTED]"
		truncated := true
		status := models.RunnerToolFailed
		record := models.RunnerAuditRecord{
			AuditVersion: models.RunnerAuditVersion, RunID: "run-1", RunAttempt: 2, Sequence: 3,
			Timestamp: time.Date(2026, 10, 5, 8, 0, 0, 0, time.UTC), Type: models.RunnerAuditToolOutput,
			ToolCallID: "call-1", ToolName: "shell", Status: &status,
			Payload: models.RunnerAuditPayload{Text: &text, Truncated: &truncated},
		}
		Expect(audits.AppendAudit(ctx, record)).To(Succeed())
		saved, err := audits.ListAfter(ctx, "run-1", 0, 100)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(Equal([]models.RunAuditRow{{ID: 1, Record: record}}))
	})

	It("returns empty pages for runs without records", func() {
		Expect(events.ListAfter(ctx, "run-1", 0, 100)).To(BeEmpty())
		Expect(audits.ListAfter(ctx, "run-1", 0, 100)).To(BeEmpty())
	})

	It("returns database errors rather than empty pages", func() {
		Expect(store.Close()).To(Succeed())
		_, err := events.ListAfter(ctx, "run-1", 0, 100)
		Expect(err).To(HaveOccurred())
		_, err = audits.ListAfter(ctx, "run-1", 0, 100)
		Expect(err).To(HaveOccurred())
	})
})
