package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("submission MCP route", func() {
	var handler http.Handler
	var store *sqlite.Store
	var submissions *sqlite.RunSubmissionStore
	ctx := context.Background()
	const path = "/internal/v1/runs/run-1/attempts/1/mcp"

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		submissions = sqlite.NewRunSubmissionStore(store)
		_, _, err = store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{RunAttempt: 1},
			Spec: models.RunSpec{Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"string"}`)}},
		})
		Expect(err).NotTo(HaveOccurred())
		service := services.NewSubmissionService(services.SubmissionServiceSpec{
			Runs: store, Submissions: submissions, Artifacts: artifacts.NewFilesystemVerifier(GinkgoT().TempDir()),
		})
		handler, err = NewRunnerServer("127.0.0.1:0", ServerSpec{
			SupervisorService: services.NewSupervisorService(store),
			RunStreamService: services.NewRunStreamService(
				services.RunStreamServiceSpec{
					Runs:   store,
					Events: sqlite.NewRunEventStore(store),
					Audit:  sqlite.NewRunAuditStore(store),
				},
			),
			RunService: services.NewRunService(
				services.RunServiceSpec{Runs: store, Submissions: sqlite.NewRunSubmissionStore(store), Queue: routeEnqueuer{}},
			),
			SubmissionService: service,
			APIToken:          "backend-token",
		})
		Expect(err).NotTo(HaveOccurred())
	})

	connect := func() *mcp.ClientSession {
		server := httptest.NewServer(handler)
		DeferCleanup(server.Close)
		client := mcp.NewClient(&mcp.Implementation{Name: "test-runner", Version: "1"}, nil)
		session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: server.URL + path}, nil)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(session.Close()).To(Succeed()) })
		return session
	}

	It("rejects a late candidate through the MCP tool", func() {
		runs := services.NewRunService(services.RunServiceSpec{Runs: store})
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 1)).To(Succeed())
		session := connect()
		response, err := session.CallTool(
			ctx,
			&mcp.CallToolParams{Name: "submit_response", Arguments: json.RawMessage(`{"kind":"result","value":"Too late"}`)},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(response.IsError).To(BeTrue())
		Expect(response.Content[0].(*mcp.TextContent).Text).To(ContainSubstring("run processing is complete"))
		saved, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
		stored, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(BeZero())
	})

	It("discovers the run's tool without backend authentication", func() {
		session := connect()
		tools, err := session.ListTools(ctx, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(tools.Tools).To(HaveLen(1))
		Expect(tools.Tools[0].Name).To(Equal("submit_response"))
		encoded, err := json.Marshal(tools.Tools[0].InputSchema)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(encoded)).To(ContainSubstring(`"value":{"type":"string"}`))
	})

	It("returns rejection feedback, then persists an accepted repair", func() {
		session := connect()
		rejected, err := session.CallTool(
			ctx,
			&mcp.CallToolParams{Name: "submit_response", Arguments: json.RawMessage(`{"kind":"result","value":42}`)},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(rejected.IsError).To(BeTrue())
		saved, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
		accepted, err := session.CallTool(
			ctx,
			&mcp.CallToolParams{Name: "submit_response", Arguments: json.RawMessage(`{"kind":"result","value":"Done"}`)},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted.IsError).To(BeFalse())
		Expect(
			accepted.Content[0].(*mcp.TextContent).Text,
		).To(MatchJSON(`{"accepted":true,"attempt":2,"maxAttempts":20,"attemptsRemaining":18,` +
			`"errors":[],"guidance":"Response accepted. Stop using tools and finish this turn."}`))
		saved, err = submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).NotTo(BeNil())
		Expect(saved.Submission.Result.Value).To(MatchJSON(`"Done"`))
	})

	DescribeTable("rejects invalid route identities before handling MCP",
		func(url string, status int) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, url, nil))
			Expect(response.Code).To(Equal(status), response.Body.String())
			run, err := store.Get(ctx, "run-1")
			Expect(err).NotTo(HaveOccurred())
			Expect(run.Status.SubmissionAttempts).To(BeZero())
		},
		Entry("non-numeric attempt", "/internal/v1/runs/run-1/attempts/abc/mcp", http.StatusBadRequest),
		Entry("zero attempt", "/internal/v1/runs/run-1/attempts/0/mcp", http.StatusBadRequest),
		Entry("negative attempt", "/internal/v1/runs/run-1/attempts/-1/mcp", http.StatusBadRequest),
		Entry("different attempt", "/internal/v1/runs/run-1/attempts/2/mcp", http.StatusConflict),
		Entry("missing run", "/internal/v1/runs/missing/attempts/1/mcp", http.StatusNotFound),
	)

	It("rejects a connected client's calls once its attempt becomes stale", func() {
		session := connect()
		Expect(store.IncrementRunAttempt(ctx, "run-1")).To(Succeed())
		_, err := session.CallTool(
			ctx,
			&mcp.CallToolParams{Name: "submit_response", Arguments: json.RawMessage(`{"kind":"result","value":"Done"}`)},
		)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring(http.StatusText(http.StatusConflict)))
		saved, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
	})
})
