package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("run SSE endpoints", func() {
	ctx := context.Background()
	var store *sqlite.Store
	var events *sqlite.RunEventStore
	var audit *sqlite.RunAuditStore
	var runs services.RunService
	var server *httptest.Server
	var requestFinished chan struct{}

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, _, err = store.Create(ctx, models.Run{ID: "run-1", Status: models.RunStatus{RunAttempt: 2}})
		Expect(err).NotTo(HaveOccurred())
		events = sqlite.NewRunEventStore(store)
		audit = sqlite.NewRunAuditStore(store)
		runs = services.NewRunService(services.RunServiceSpec{Runs: store})
		handler, err := NewBackendServer("127.0.0.1:0", ServerSpec{
			SupervisorService: services.NewSupervisorService(store),
			APIToken:          "supervisor-token",
			RunService:        runs,
			SubmissionService: services.NewSubmissionService(services.SubmissionServiceSpec{Runs: store}),
			RunStreamService: services.NewRunStreamService(
				services.RunStreamServiceSpec{Runs: store, Events: events, Audit: audit},
			),
		})
		Expect(err).NotTo(HaveOccurred())
		requestFinished = make(chan struct{}, 10)
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler.ServeHTTP(w, r)
			requestFinished <- struct{}{}
		}))
		DeferCleanup(server.Close)
	})

	connect := func(path, token, lastID string) *http.Response {
		request, err := http.NewRequest(http.MethodGet, server.URL+"/internal/v1/runs/"+path, nil)
		Expect(err).NotTo(HaveOccurred())
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		if lastID != "" {
			request.Header.Set("Last-Event-ID", lastID)
		}
		response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(response.Body.Close)
		return response
	}
	readBody := func(response *http.Response) string {
		body, err := io.ReadAll(response.Body)
		Expect(err).NotTo(HaveOccurred())
		return string(body)
	}
	appendEvent := func(attempt int, text string) {
		truncated := false
		Expect(events.AppendEvent(ctx, models.RunnerProgressEvent{
			RunnerEventEnvelope: models.RunnerEventEnvelope{
				ProtocolVersion: 2,
				RunID:           "run-1",
				RunAttempt:      attempt,
				Sequence:        1,
				Timestamp:       time.Now().UTC(),
				Type:            models.RunnerEventAssistantMessage,
			},
			Text:      &text,
			Truncated: &truncated,
		})).To(Succeed())
	}

	DescribeTable("authenticates both streams", func(endpoint, token string) {
		response := connect("run-1/"+endpoint, token, "")
		Expect(response.StatusCode).To(Equal(http.StatusUnauthorized))
	},
		Entry("events without token", "events", ""),
		Entry("events wrong token", "events", "wrong"),
		Entry("audit without token", "audit", ""),
		Entry("audit wrong token", "audit", "wrong"),
	)

	DescribeTable("rejects invalid cursors before opening SSE", func(suffix, lastID string) {
		response := connect("run-1/"+suffix, "supervisor-token", lastID)
		Expect(response.StatusCode).To(Equal(http.StatusBadRequest))
		Expect(response.Header.Get("Content-Type")).To(Equal("application/json"))
	},
		Entry("negative query", "events?after=-1", ""),
		Entry("invalid query", "audit?after=no", ""),
		Entry("negative header", "events", "-1"),
		Entry("invalid header", "audit", "no"),
		Entry("overflow header", "events", "9223372036854775808"),
	)

	It("returns 404 for a missing run before opening SSE", func() {
		response := connect("missing/events", "supervisor-token", "")
		Expect(response.StatusCode).To(Equal(http.StatusNotFound))
	})

	It("returns 503 when storage is unavailable before opening SSE", func() {
		Expect(store.Close()).To(Succeed())
		response := connect("run-1/events", "supervisor-token", "")
		Expect(response.StatusCode).To(Equal(http.StatusServiceUnavailable))
	})

	It("replays events across attempts with database cursor IDs", func() {
		appendEvent(1, "first")
		appendEvent(2, "second\nline")
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		response := connect("run-1/events?after=1", "supervisor-token", "")
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		Expect(response.Header.Get("Content-Type")).To(Equal("text/event-stream"))
		Expect(response.Header.Get("Cache-Control")).To(Equal("no-store"))
		frames := readBody(response)
		Expect(frames).To(HavePrefix("id: 2\nevent: assistant.message\ndata: "))
		Expect(frames).To(ContainSubstring(`"runAttempt":2`))
		Expect(frames).To(ContainSubstring(`"sequence":2`))
		Expect(frames).To(ContainSubstring(`"text":"second\nline"`))
		Expect(frames).NotTo(ContainSubstring("first"))
		Expect(frames).To(HaveSuffix("event: stream.end\ndata: {}\n\n"))
	})

	It("uses Last-Event-ID over after on reconnect", func() {
		appendEvent(1, "first")
		appendEvent(2, "second")
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		response := connect("run-1/events?after=0", "supervisor-token", "1")
		Expect(readBody(response)).To(HavePrefix("id: 2\nevent: assistant.message\n"))
	})

	It("replays redacted audit payloads on their own stream", func() {
		text, truncated := "[REDACTED]", false
		Expect(audit.AppendAudit(ctx, models.RunnerAuditRecord{
			AuditVersion: 1, RunID: "run-1", RunAttempt: 2, Sequence: 7, Timestamp: time.Now().UTC(),
			Type: models.RunnerAuditToolInput, ToolCallID: "call-1", ToolName: "shell",
			Payload: models.RunnerAuditPayload{Text: &text, Truncated: &truncated},
		})).To(Succeed())
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		response := connect("run-1/audit", "supervisor-token", "")
		frames := readBody(response)
		Expect(frames).To(HavePrefix("id: 1\nevent: tool.input\ndata: "))
		Expect(frames).To(ContainSubstring(`"sequence":1`))
		Expect(frames).To(ContainSubstring(`"text":"[REDACTED]"`))
		Expect(frames).To(HaveSuffix("event: stream.end\ndata: {}\n\n"))
		resumed := connect("run-1/audit", "supervisor-token", "1")
		Expect(readBody(resumed)).To(Equal("event: stream.end\ndata: {}\n\n"))
	})

	It("flushes new records before completion and waits for supervisor completion", func() {
		response := connect("run-1/events", "supervisor-token", "")
		appendEvent(2, "still running")
		reader := bufio.NewReader(response.Body)
		var frame strings.Builder
		for {
			line, err := reader.ReadString('\n')
			Expect(err).NotTo(HaveOccurred())
			frame.WriteString(line)
			if line == "\n" {
				break
			}
		}
		Expect(frame.String()).To(ContainSubstring("still running"))
		Consistently(requestFinished, 100*time.Millisecond).ShouldNot(Receive())
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		remaining, err := io.ReadAll(reader)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(remaining)).To(Equal("event: stream.end\ndata: {}\n\n"))
	})

	It("lets one subscriber disconnect without stopping another", func() {
		first := connect("run-1/events", "supervisor-token", "")
		second := connect("run-1/events", "supervisor-token", "")
		Expect(first.Body.Close()).To(Succeed())
		Eventually(requestFinished).Should(Receive())
		appendEvent(2, "delivered to remaining subscriber")
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		body := readBody(second)
		Expect(body).To(ContainSubstring("delivered to remaining subscriber"))
		Expect(body).To(HaveSuffix("event: stream.end\ndata: {}\n\n"))
	})

	DescribeTable("ends after execution completion while checkpoint capture is unfinished", func(endpoint, reason string) {
		appendEvent(2, "done")
		Expect(runs.RecordExecutionCompleted(ctx, "run-1", 2)).To(Succeed())
		Expect(runs.RecordCheckpointNotReady(ctx, "run-1", 2, reason, "Checkpoint unfinished.")).To(Succeed())
		response := connect("run-1/"+endpoint, "supervisor-token", "")
		Expect(readBody(response)).To(HaveSuffix("event: stream.end\ndata: {}\n\n"))
		run, err := runs.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeFalse())
	}, Entry("events during capture", "events", models.RunCheckpointCapturingReason),
		Entry("audit during capture", "audit", models.RunCheckpointCapturingReason),
		Entry("events after capture failure", "events", models.RunCheckpointCaptureFailedReason),
		Entry("audit after capture failure", "audit", models.RunCheckpointCaptureFailedReason))

	It("stops following when the client disconnects", func() {
		response := connect("run-1/events", "supervisor-token", "")
		Expect(response.Body.Close()).To(Succeed())
		Eventually(requestFinished).Should(Receive())
	})

	DescribeTable(
		"reports capture failures only on the affected stream",
		func(endpoint string, failure models.RunFailureCode, errorCode string) {
			Expect(
				runs.RecordCompletedWithFailure(ctx, "run-1", 2, models.RunFailure{Code: failure, Message: "private diagnostic"}),
			).To(Succeed())
			response := connect("run-1/"+endpoint, "supervisor-token", "")
			body := readBody(response)
			if errorCode != "" {
				Expect(body).To(HavePrefix("event: stream.error\ndata: "))
				Expect(body).To(ContainSubstring(`"code":"` + errorCode + `"`))
				Expect(body).NotTo(ContainSubstring("stream.end"))
				Expect(body).NotTo(ContainSubstring("private diagnostic"))
			} else {
				Expect(body).To(Equal("event: stream.end\ndata: {}\n\n"))
			}
		},
		Entry("event capture failed", "events", models.RunFailureEventCapture, "event_capture_failed"),
		Entry("audit capture failed", "audit", models.RunFailureAuditCapture, "audit_capture_failed"),
		Entry("audit failure does not fail progress stream", "events", models.RunFailureAuditCapture, ""),
		Entry("task failure still ends the stream normally", "events", models.RunFailureRunnerProtocol, ""),
	)

	It("reports a storage failure after headers as stream.error", func() {
		response := connect("run-1/events", "supervisor-token", "")
		Expect(store.Close()).To(Succeed())
		body := readBody(response)
		Expect(body).To(HavePrefix("event: stream.error\ndata: "))
		Expect(body).NotTo(ContainSubstring("stream.end"))
		var failure api.APIError
		data := strings.TrimSuffix(strings.TrimPrefix(body, "event: stream.error\ndata: "), "\n\n")
		Expect(json.Unmarshal([]byte(data), &failure)).To(Succeed())
		Expect(failure.Code).To(Equal("unavailable"))
	})
})
