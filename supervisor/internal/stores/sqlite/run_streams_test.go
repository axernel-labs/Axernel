package sqlite

import (
	"context"
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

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
			ID: "run-1", Status: models.RunStatus{Phase: models.RunPreparing},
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
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 1, Timestamp: timestamp,
				Type: models.RunnerEventSessionReady,
			},
			SessionID: &sessionID, Mode: &mode,
		}
		second := models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 2, Timestamp: timestamp,
				Type: models.RunnerEventExecutionStarted,
			},
		}
		toolCompleted := models.RunnerToolCompletedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 3, Timestamp: timestamp,
				Type: models.RunnerEventToolCompleted,
			},
			ToolCallID: toolCallID, ToolName: toolName, Status: models.RunnerToolFailed,
		}
		finished := models.RunnerExecutionFinishedEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: models.RunnerProtocolVersion, RunID: "run-1", Sequence: 4, Timestamp: timestamp,
				Type: models.RunnerEventExecutionFinished,
			},
			SessionID: &sessionID, Status: models.RunnerExecutionCompleted,
		}
		audit := models.RunnerAuditRecord{
			AuditVersion: models.RunnerAuditVersion, RunID: "run-1", Sequence: 1, Timestamp: timestamp,
			Type: models.RunnerAuditToolInput, ToolCallID: "tool-1", ToolName: "shell",
			Payload: models.RunnerAuditPayload{Text: &text, Truncated: &truncated},
		}
		Expect(store.AppendEvent(ctx, first)).To(Succeed())
		Expect(store.AppendEvent(ctx, second)).To(Succeed())
		Expect(store.AppendEvent(ctx, toolCompleted)).To(Succeed())
		Expect(store.AppendEvent(ctx, finished)).To(Succeed())
		Expect(store.AppendAudit(ctx, audit)).To(Succeed())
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
		Expect(records).To(Equal([]string{string(firstJSON), string(secondJSON), string(toolCompletedJSON), string(finishedJSON)}))
		Expect(records[2]).To(ContainSubstring(`"type":"tool.completed"`))
		Expect(records[2]).To(ContainSubstring(`"status":"failed"`))
		Expect(records[3]).To(ContainSubstring(`"type":"execution.finished"`))
		Expect(records[3]).To(ContainSubstring(`"status":"completed"`))

		var savedAudit []byte
		Expect(store.db.QueryRowContext(ctx, `SELECT record FROM run_audit WHERE run_id = ?`, "run-1").Scan(&savedAudit)).To(Succeed())
		Expect(string(savedAudit)).To(Equal(string(auditJSON)))
	})

	It("rejects records for an unknown run", func() {
		Expect(store.AppendEvent(ctx, models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{RunID: "missing"}})).NotTo(Succeed())
		Expect(store.AppendAudit(ctx, models.RunnerAuditRecord{RunID: "missing"})).NotTo(Succeed())
	})
})
