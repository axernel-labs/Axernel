package runnerprocess_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestProcessObserver(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Runner Process Observer")
}

type testProcess struct {
	stdout  io.Reader
	audit   io.Reader
	waitErr error
	waited  bool
}

type oneByteReader struct{ *strings.Reader }

func (r *oneByteReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return r.Reader.Read(p[:1])
}

func (p *testProcess) Stdout() io.Reader { return p.stdout }
func (p *testProcess) Audit() io.Reader {
	if p.audit == nil {
		return strings.NewReader("")
	}
	return p.audit
}
func (p *testProcess) Kill() error {
	panic("observer must not kill the process")
}

func (p *testProcess) Wait() error {
	p.waited = true
	return p.waitErr
}
func event(sequence int, eventType models.RunnerEventType, fields string) string {
	return fmt.Sprintf(
		`{"protocolVersion":2,"runId":"run-1","runAttempt":1,"sequence":%d,`+
			`"timestamp":"2026-09-27T08:00:00Z","type":%q%s}`+"\n",
		sequence, eventType, fields,
	)
}

func audit(sequence int, auditType models.RunnerAuditType, fields string) string {
	return fmt.Sprintf(
		`{"auditVersion":1,"runId":"run-1","runAttempt":1,"sequence":%d,`+
			`"timestamp":"2026-09-27T08:00:00Z","type":%q,"toolCallId":"tool-1",`+
			`"toolName":"shell","payload":{"text":"redacted","truncated":false}%s}`+"\n",
		sequence,
		auditType,
		fields,
	)
}

var _ = Describe("observing an already-started runner", func() {
	var (
		ctx          context.Context
		store        *sqlite.Store
		queryDB      *sql.DB
		observer     *runnerprocess.Observer
		result       runnerprocess.ProcessObservation
		notification func(context.Context, string, models.RunnerEventType) error
		observerLog  bytes.Buffer
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		path := filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite")
		store, err = sqlite.Open(ctx, path)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		queryDB, err = sql.Open("sqlite", path)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(queryDB.Close)
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		observerLog.Reset()
		notification = func(context.Context, string, models.RunnerEventType) error { return nil }
		observer = runnerprocess.NewObserver(runnerprocess.ObserverSpec{
			Events: sqlite.NewRunEventStore(store), Audit: sqlite.NewRunAuditStore(store),
			Logger: logger.NewLoggerWithWriter(&observerLog),
			OnEventSaved: func(ctx context.Context, runID string, eventType models.RunnerEventType) error {
				return notification(ctx, runID, eventType)
			},
		})
	})

	It("notifies only after the event is persisted", func() {
		var notified []models.RunnerEventType
		notification = func(ctx context.Context, runID string, eventType models.RunnerEventType) error {
			var count int
			if err := queryDB.QueryRowContext(
				ctx,
				"SELECT count(*) FROM run_events WHERE run_id = ? AND json_extract(record, '$.type') = ?",
				runID, eventType,
			).
				Scan(&count); err != nil {
				return err
			}
			if count != 1 {
				return fmt.Errorf("event was not saved before notification")
			}
			notified = append(notified, eventType)
			return nil
		}
		process := &testProcess{stdout: strings.NewReader(
			event(1, models.RunnerEventExecutionStarted, "") +
				event(2, models.RunnerEventExecutionFinished, `,"status":"completed"`),
		)}
		result := observer.Observe(ctx, "run-1", 1, process)
		Expect(result.EventCaptureError).NotTo(HaveOccurred())
		Expect(notified).To(Equal([]models.RunnerEventType{
			models.RunnerEventExecutionStarted,
			models.RunnerEventExecutionFinished,
		}))
		Expect(observerLog.String()).To(BeEmpty())
	})

	It("logs notification failures and continues capturing events", func() {
		notification = func(context.Context, string, models.RunnerEventType) error { return errors.New("queue unavailable") }
		process := &testProcess{stdout: strings.NewReader(
			event(1, models.RunnerEventExecutionStarted, "") +
				event(2, models.RunnerEventExecutionFinished, `,"status":"completed"`),
		)}
		result := observer.Observe(ctx, "run-1", 1, process)
		Expect(result.EventCaptureError).NotTo(HaveOccurred())
		finished, err := sqlite.NewRunEventStore(store).ExecutionFinishedEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(finished).NotTo(BeNil())
		Expect(observerLog.String()).To(ContainSubstring("queue unavailable"))
	})

	It("does not notify when persistence fails", func() {
		notified := false
		notification = func(context.Context, string, models.RunnerEventType) error { notified = true; return nil }
		Expect(store.Close()).To(Succeed())
		process := &testProcess{stdout: strings.NewReader(event(1, models.RunnerEventExecutionFinished, `,"status":"completed"`))}
		result := observer.Observe(ctx, "run-1", 1, process)
		Expect(result.EventCaptureError).To(MatchError(ContainSubstring("save runner event")))
		Expect(notified).To(BeFalse())
	})

	It("records startup and terminal events without changing run status", func() {
		stdout := strings.Join([]string{
			event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`),
			event(2, models.RunnerEventExecutionStarted, ""),
			event(3, models.RunnerEventAssistantMessage, `,"text":"Done","truncated":false`),
			event(4, models.RunnerEventToolCompleted, `,"toolCallId":"tool-1","toolName":"shell","status":"failed"`),
			event(5, models.RunnerEventExecutionFinished, `,"status":"completed","sessionId":"session-1"`),
		}, "")
		process := &testProcess{
			stdout: strings.NewReader(stdout),
			audit: strings.NewReader(
				audit(1, models.RunnerAuditToolInput, "") + audit(2, models.RunnerAuditToolOutput, `,"status":"succeeded"`),
			),
		}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventCaptureError).NotTo(HaveOccurred())
		Expect(result.AuditCaptureError).NotTo(HaveOccurred())
		Expect(result.ExitError).NotTo(HaveOccurred())
		finished, err := sqlite.NewRunEventStore(store).ExecutionFinishedEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(finished).NotTo(BeNil())
		Expect(finished.Status).To(Equal(models.RunnerExecutionCompleted))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions).To(BeEmpty())
		var eventCount, auditCount int
		Expect(
			queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_events WHERE run_id = ?`, "run-1").Scan(&eventCount),
		).To(Succeed())
		Expect(
			queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_audit WHERE run_id = ?`, "run-1").Scan(&auditCount),
		).To(Succeed())
		Expect(eventCount).To(Equal(5))
		Expect(auditCount).To(Equal(2))
	})

	It("reports an event stream that skips a sequence", func() {
		process := &testProcess{stdout: strings.NewReader(
			event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`) +
				event(3, models.RunnerEventExecutionStarted, ""),
		)}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventCaptureError).To(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Conditions).To(BeEmpty())
	})

	It("keeps two attempts separate even when their sequence numbers restart", func() {
		events := sqlite.NewRunEventStore(store)
		for _, attempt := range []int{1, 2} {
			ready, err := events.FirstSessionReadyEvent(ctx, "run-1", attempt)
			Expect(err).NotTo(HaveOccurred())
			Expect(ready).To(BeNil())
			started, err := events.FirstExecutionStartedEvent(ctx, "run-1", attempt)
			Expect(err).NotTo(HaveOccurred())
			Expect(started).To(BeNil())

			stdout := event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"resumed"`) +
				event(2, models.RunnerEventExecutionStarted, "") +
				event(3, models.RunnerEventExecutionFinished, `,"status":"completed","sessionId":"session-1"`)
			attemptField := fmt.Sprintf(`"runAttempt":%d`, attempt)
			process := &testProcess{
				stdout: strings.NewReader(strings.ReplaceAll(stdout, `"runAttempt":1`, attemptField)),
				audit: strings.NewReader(strings.ReplaceAll(
					audit(1, models.RunnerAuditToolInput, ""), `"runAttempt":1`, attemptField,
				)),
			}
			result = observer.Observe(ctx, "run-1", attempt, process)
			Expect(result.EventCaptureError).NotTo(HaveOccurred())
			Expect(result.AuditCaptureError).NotTo(HaveOccurred())

			ready, err = events.FirstSessionReadyEvent(ctx, "run-1", attempt)
			Expect(err).NotTo(HaveOccurred())
			Expect(ready).NotTo(BeNil())
			Expect(ready.RunAttempt).To(Equal(attempt))
			Expect(ready.Sequence).To(Equal(uint64(1)))
			started, err = events.FirstExecutionStartedEvent(ctx, "run-1", attempt)
			Expect(err).NotTo(HaveOccurred())
			Expect(started).NotTo(BeNil())
			Expect(started.RunAttempt).To(Equal(attempt))
			Expect(started.Sequence).To(Equal(uint64(2)))

			var auditCount int
			Expect(queryDB.QueryRowContext(ctx,
				`SELECT count(*) FROM run_audit WHERE run_id = ? AND json_extract(record, '$.runAttempt') = ?`,
				"run-1", attempt).Scan(&auditCount)).To(Succeed())
			Expect(auditCount).To(Equal(1))
		}
	})

	It("rejects event and audit records from a different attempt before saving them", func() {
		process := &testProcess{
			stdout: strings.NewReader(
				event(1, models.RunnerEventExecutionFinished, `,"status":"completed","sessionId":"session-1"`),
			),
			audit: strings.NewReader(audit(1, models.RunnerAuditToolInput, "")),
		}
		result = observer.Observe(ctx, "run-1", 2, process)
		Expect(result.EventCaptureError).To(HaveOccurred())
		Expect(result.AuditCaptureError).To(HaveOccurred())
		Expect(process.waited).To(BeTrue())
		var eventCount, auditCount int
		Expect(queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_events`).Scan(&eventCount)).To(Succeed())
		Expect(queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_audit`).Scan(&auditCount)).To(Succeed())
		Expect(eventCount).To(BeZero())
		Expect(auditCount).To(BeZero())
	})

	It("reports a different run ID", func() {
		stdout := strings.Replace(
			event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`),
			"run-1",
			"run-other",
			1,
		)
		process := &testProcess{stdout: strings.NewReader(stdout)}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventCaptureError).To(HaveOccurred())
	})

	It("reports malformed JSON", func() {
		process := &testProcess{stdout: strings.NewReader("{bad json}\n")}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventCaptureError).To(HaveOccurred())
	})

	It("drains stdout after a malformed record", func() {
		stdout := &oneByteReader{Reader: strings.NewReader("{bad json}\n" + event(2, models.RunnerEventExecutionStarted, ""))}
		process := &testProcess{stdout: stdout}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(result.EventCaptureError).To(HaveOccurred())
		Expect(stdout.Len()).To(BeZero())
		Expect(process.waited).To(BeTrue())
	})

	It("reports an invalid audit stream", func() {
		process := &testProcess{
			stdout: strings.NewReader(
				event(
					1,
					models.RunnerEventExecutionFinished,
					`,"status":"failed","error":{"code":"MODEL_FAILED","message":"failed"}`,
				),
			),
			audit: strings.NewReader(audit(2, models.RunnerAuditToolInput, "")),
		}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.AuditCaptureError).To(HaveOccurred())
	})

	It("accepts EOF without a terminal event", func() {
		process := &testProcess{stdout: strings.NewReader(
			event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`),
		)}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventCaptureError).NotTo(HaveOccurred())
	})

	It("reports a process failure after a valid terminal event", func() {
		exitErr := errors.New("exit status 1")
		process := &testProcess{
			stdout: strings.NewReader(
				event(
					1,
					models.RunnerEventExecutionFinished,
					`,"status":"failed","error":{"code":"MODEL_FAILED","message":"failed"}`,
				),
			),
			waitErr: exitErr,
		}

		result = observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		finished, err := sqlite.NewRunEventStore(store).ExecutionFinishedEvent(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(finished).NotTo(BeNil())
		Expect(finished.Status).To(Equal(models.RunnerExecutionFailed))
		Expect(result.ExitError).To(MatchError(exitErr))
	})
})
