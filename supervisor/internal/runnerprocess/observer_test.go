package runnerprocess_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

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
func (p *testProcess) Wait() error {
	p.waited = true
	return p.waitErr
}
func event(sequence int, eventType models.RunnerEventType, fields string) string {
	return fmt.Sprintf(
		`{"protocolVersion":2,"runId":"run-1","runAttempt":1,"sequence":%d,"timestamp":"2026-09-27T08:00:00Z","type":%q%s}`+"\n",
		sequence, eventType, fields,
	)
}

func audit(sequence int, auditType models.RunnerAuditType, fields string) string {
	return fmt.Sprintf(
		`{"auditVersion":1,"runId":"run-1","runAttempt":1,"sequence":%d,"timestamp":"2026-09-27T08:00:00Z","type":%q,"toolCallId":"tool-1","toolName":"shell","payload":{"text":"redacted","truncated":false}%s}`+"\n",
		sequence, auditType, fields,
	)
}

var _ = Describe("observing an already-started runner", func() {
	var (
		ctx      context.Context
		store    *sqlite.Store
		queryDB  *sql.DB
		observer *runnerprocess.Observer
		result   runnerprocess.Observation
		calls    int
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
			ID: "run-1", Status: models.RunStatus{Phase: models.RunPreparing},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		calls = 0
		observer = runnerprocess.NewObserver(sqlite.NewRunEventStore(store), sqlite.NewRunAuditStore(store), func(runID string, observed runnerprocess.Observation) {
			Expect(runID).To(Equal("run-1"))
			calls++
			result = observed
		})
	})

	It("records startup events and reports the terminal status after process exit", func() {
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

		observer.Observe(ctx, "run-1", 1, process)

		Expect(calls).To(Equal(1))
		Expect(process.waited).To(BeTrue())
		Expect(result.EventError).NotTo(HaveOccurred())
		Expect(result.AuditError).NotTo(HaveOccurred())
		Expect(result.ProcessError).NotTo(HaveOccurred())
		Expect(result.TerminalStatus).To(Equal(models.RunnerExecutionCompleted))
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Phase).To(Equal(models.RunPreparing))
		var eventCount, auditCount int
		Expect(queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_events WHERE run_id = ?`, "run-1").Scan(&eventCount)).To(Succeed())
		Expect(queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_audit WHERE run_id = ?`, "run-1").Scan(&auditCount)).To(Succeed())
		Expect(eventCount).To(Equal(5))
		Expect(auditCount).To(Equal(2))
	})

	It("reports an event stream that skips a sequence", func() {
		process := &testProcess{stdout: strings.NewReader(
			event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`) +
				event(3, models.RunnerEventExecutionStarted, ""),
		)}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(calls).To(Equal(1))
		Expect(process.waited).To(BeTrue())
		Expect(result.EventError).To(HaveOccurred())
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.Phase).To(Equal(models.RunPreparing))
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
			observer.Observe(ctx, "run-1", attempt, process)
			Expect(result.EventError).NotTo(HaveOccurred())
			Expect(result.AuditError).NotTo(HaveOccurred())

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
			stdout: strings.NewReader(event(1, models.RunnerEventExecutionFinished, `,"status":"completed","sessionId":"session-1"`)),
			audit:  strings.NewReader(audit(1, models.RunnerAuditToolInput, "")),
		}
		observer.Observe(ctx, "run-1", 2, process)
		Expect(result.EventError).To(HaveOccurred())
		Expect(result.AuditError).To(HaveOccurred())
		Expect(process.waited).To(BeTrue())
		var eventCount, auditCount int
		Expect(queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_events`).Scan(&eventCount)).To(Succeed())
		Expect(queryDB.QueryRowContext(ctx, `SELECT count(*) FROM run_audit`).Scan(&auditCount)).To(Succeed())
		Expect(eventCount).To(BeZero())
		Expect(auditCount).To(BeZero())
	})

	It("reports a different run ID", func() {
		stdout := strings.Replace(event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`), "run-1", "run-other", 1)
		process := &testProcess{stdout: strings.NewReader(stdout)}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventError).To(HaveOccurred())
		Expect(calls).To(Equal(1))
	})

	It("reports malformed JSON", func() {
		process := &testProcess{stdout: strings.NewReader("{bad json}\n")}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventError).To(HaveOccurred())
		Expect(calls).To(Equal(1))
	})

	It("drains stdout after a malformed record", func() {
		stdout := &oneByteReader{Reader: strings.NewReader("{bad json}\n" + event(2, models.RunnerEventExecutionStarted, ""))}
		process := &testProcess{stdout: stdout}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(result.EventError).To(HaveOccurred())
		Expect(stdout.Len()).To(BeZero())
		Expect(process.waited).To(BeTrue())
	})

	It("reports an invalid audit stream", func() {
		process := &testProcess{
			stdout: strings.NewReader(event(1, models.RunnerEventExecutionFinished, `,"status":"failed","error":{"code":"MODEL_FAILED","message":"failed"}`)),
			audit:  strings.NewReader(audit(2, models.RunnerAuditToolInput, "")),
		}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.AuditError).To(HaveOccurred())
		Expect(calls).To(Equal(1))
	})

	It("reports a missing terminal event", func() {
		process := &testProcess{stdout: strings.NewReader(
			event(1, models.RunnerEventSessionReady, `,"sessionId":"session-1","mode":"fresh"`),
		)}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.EventError).To(HaveOccurred())
		Expect(result.TerminalStatus).To(BeEmpty())
	})

	It("reports a process failure after a valid terminal event", func() {
		exitErr := errors.New("exit status 1")
		process := &testProcess{
			stdout:  strings.NewReader(event(1, models.RunnerEventExecutionFinished, `,"status":"failed","error":{"code":"MODEL_FAILED","message":"failed"}`)),
			waitErr: exitErr,
		}

		observer.Observe(ctx, "run-1", 1, process)

		Expect(process.waited).To(BeTrue())
		Expect(result.TerminalStatus).To(Equal(models.RunnerExecutionFailed))
		Expect(result.ProcessError).To(MatchError(exitErr))
	})
})
