package axernel_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	axernel "github.com/axernel-labs/axernel/sdk/go"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/samber/lo"
)

type fakeServer struct {
	url string

	listOrganisations fakeEndpoint
	listProjects      fakeEndpoint
	listModels        fakeEndpoint
	listEnvironments  fakeEndpoint
	createAgent       fakeEndpoint
	getAgent          fakeEndpoint
	updateAgent       fakeEndpoint

	createSession fakeEndpoint
	getSession    fakeEndpoint
	createRun     fakeEndpoint
	getRun        fakeEndpoint
	runEvents     fakeEndpoint
}

func startFakeServer() *fakeServer {
	server := &fakeServer{}
	server.listOrganisations.respondWith(tokenOrganisation)
	server.listModels.respondWith(fastModelOnly)
	server.listEnvironments.respondWith(pythonEnvironmentOnly)
	server.createAgent.respondWith(agentSaved)
	server.getAgent.respondWith(agentSaved)
	server.updateAgent.respondWith(agentSaved)
	server.getSession.respondWith(sessionFound)
	server.createRun.respondWith(runCreated)
	server.getRun.respondWith(runStillRunning)

	routes := http.NewServeMux()
	routes.Handle("GET /api/v1/users/current/organisations", &server.listOrganisations)
	routes.Handle("GET /api/v1/organisations/org-1/projects", &server.listProjects)
	routes.Handle("GET /api/v1/organisations/org-1/configured-models", &server.listModels)
	routes.Handle("GET /api/v1/projects/project-1/environments", &server.listEnvironments)
	routes.Handle("POST /api/v1/projects/project-1/agents", &server.createAgent)
	routes.Handle("GET /api/v1/projects/project-1/agents/agent-1", &server.getAgent)
	routes.Handle("PUT /api/v1/projects/project-1/agents/agent-1", &server.updateAgent)
	routes.Handle("POST /api/v1/projects/project-1/sessions", &server.createSession)
	routes.Handle("GET /api/v1/projects/project-1/sessions/session-1", &server.getSession)
	routes.Handle("POST /api/v1/projects/project-1/sessions/session-1/runs", &server.createRun)
	routes.Handle("GET /api/v1/projects/project-1/sessions/session-1/runs/run-1", &server.getRun)
	routes.Handle("GET /api/v1/projects/project-1/sessions/session-1/runs/run-1/events", &server.runEvents)

	listener := httptest.NewServer(routes)
	DeferCleanup(listener.Close)
	server.url = listener.URL
	return server
}

func (s *fakeServer) client() *axernel.Client {
	return axernel.NewClient(axernel.ClientSpec{BaseURL: s.url, Token: "test-token"})
}

func (s *fakeServer) project() *axernel.Project {
	return s.client().Project("project-1")
}

// sendRunRequest posts body to create a run through the SDK's HTTP client, which retries it.
func (s *fakeServer) sendRunRequest(ctx context.Context, body *recordedBody) {
	GinkgoHelper()
	url := s.url + "/api/v1/projects/project-1/sessions/session-1/runs"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	Expect(err).NotTo(HaveOccurred())
	request.Header.Set("Idempotency-Key", "run-key")
	request.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(body.text)), nil
	}

	response, err := s.client().API.GetConfig().HTTPClient.Do(request)
	Expect(err).NotTo(HaveOccurred())
	Expect(response.StatusCode).To(Equal(http.StatusCreated))
	_ = response.Body.Close()
}

// recordedBody is a request body that remembers whether it was closed.
type recordedBody struct {
	io.Reader
	text   string
	closed atomic.Bool
}

func newRecordedBody(text string) *recordedBody {
	return &recordedBody{Reader: strings.NewReader(text), text: text}
}

func (b *recordedBody) Close() error {
	b.closed.Store(true)
	return nil
}

func (s *fakeServer) openSession(ctx context.Context) *axernel.Session {
	GinkgoHelper()
	session, err := s.project().Sessions.Get(ctx, "session-1")
	Expect(err).NotTo(HaveOccurred())
	return session
}

type fakeEndpoint struct {
	responses       []fakeResponse
	idempotencyKeys []string
	lastEventIDs    []string
	bodies          []string
}

type fakeResponse struct {
	status int
	body   string
}

// respondWith sets the responses in order. The last one repeats.
func (e *fakeEndpoint) respondWith(responses ...fakeResponse) {
	e.responses = responses
}

func (e *fakeEndpoint) timesCalled() int {
	return len(e.bodies)
}

func (e *fakeEndpoint) lastBody() string {
	GinkgoHelper()
	Expect(e.bodies).NotTo(BeEmpty(), "the endpoint was not called")
	return e.bodies[len(e.bodies)-1]
}

func (e *fakeEndpoint) uniqueIdempotencyKeys() []string {
	return lo.Uniq(e.idempotencyKeys)
}

func (e *fakeEndpoint) uniqueBodies() []string {
	return lo.Uniq(e.bodies)
}

func (e *fakeEndpoint) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer GinkgoRecover()
	body, err := io.ReadAll(r.Body)
	Expect(err).NotTo(HaveOccurred())
	Expect(e.responses).NotTo(BeEmpty(), "no response set for %s %s", r.Method, r.URL.Path)

	response := e.responses[min(e.timesCalled(), len(e.responses)-1)]
	e.idempotencyKeys = append(e.idempotencyKeys, r.Header.Get("Idempotency-Key"))
	e.lastEventIDs = append(e.lastEventIDs, r.Header.Get("Last-Event-ID"))
	e.bodies = append(e.bodies, string(body))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(response.status)
	_, _ = io.WriteString(w, response.body)
}

var (
	badGateway   = fakeResponse{status: http.StatusBadGateway}
	sessionFound = fakeResponse{status: http.StatusOK, body: sessionJSON}
	runCreated   = fakeResponse{status: http.StatusCreated, body: runJSON(`{"phase": "Pending"}`)}

	databaseUnavailable = fakeResponse{
		status: http.StatusServiceUnavailable,
		body:   `{"code": "database_unavailable", "message": "The database is unavailable."}`,
	}
	runStillRunning           = fakeResponse{status: http.StatusOK, body: runJSON(`{"phase": "Running"}`)}
	runCancelledButUnfinished = fakeResponse{status: http.StatusOK, body: runJSON(`{"phase": "Cancelled"}`)}
	runCancelledAndFinished   = fakeResponse{
		status: http.StatusOK,
		body:   runJSON(`{"phase": "Cancelled", "completedAt": "2026-12-11T00:00:05Z"}`),
	}

	// A stream that stops without stream.end means the connection was lost.
	firstEventThenConnectionLost = fakeResponse{status: http.StatusOK, body: messageEvent("first")}
	secondEventThenEnd           = fakeResponse{
		status: http.StatusOK,
		body:   messageEvent("second") + "event: stream.end\ndata: {}\n\n",
	}
	streamNotReady = fakeResponse{
		status: http.StatusServiceUnavailable,
		body:   `{"code": "stream_not_ready", "message": "Run stream is not ready. Retry later."}`,
	}
	sandboxGone = fakeResponse{
		status: http.StatusGone,
		body:   `{"code": "stream_source_lost", "message": "The sandbox is gone."}`,
	}
)

const sessionJSON = `{
	"id": "session-1", "projectId": "project-1", "agentId": "agent-1", "agentVersionId": "version-1",
	"computeProviderId": "provider-1", "checkpointEnabled": true, "name": "Test", "state": "idle",
	"metadata": {}, "attachments": [], "requiredActions": [],
	"createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"
}`

func runJSON(status string) string {
	return `{
		"id": "run-1", "sessionId": "session-1", "status": ` + status + `,
		"spec": {"input": {"data": {}}, "timeoutMinutes": 5},
		"createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"
	}`
}

func messageEvent(text string) string {
	return fmt.Sprintf(`id: %[1]s-id
event: assistant.message
data: {"type": "assistant.message", "text": %[1]q}

`, text)
}
