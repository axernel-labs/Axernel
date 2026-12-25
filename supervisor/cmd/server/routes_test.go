package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/axernel-labs/axernel/pkg/worker"
	"github.com/axernel-labs/axernel/supervisor/internal/services"
	"github.com/axernel-labs/axernel/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type routeEnqueuer struct{}

func (routeEnqueuer) Enqueue(worker.Operand) error { return nil }

func assignment(t testing.TB, runner *string) []byte {
	t.Helper()
	agent := map[string]any{
		"instructions": "Complete the task",
		"outputSchema": map[string]any{"type": "object"},
		"skills": []any{map[string]any{
			"archive": map[string]any{
				"path": "/axernel/skill-bundles/review.zip", "sha256": strings.Repeat("a", 64),
			},
		}},
	}
	if runner != nil {
		agent["runner"] = *runner
	}
	value := map[string]any{
		"spec": map[string]any{
			"captureCheckpointArchive": false,
			"input":                    map[string]any{"data": map[string]any{"task": "Write a report"}},
			"agent":                    agent,
			"model": map[string]any{
				"baseUrl": "https://models.example/v1", "modelId": "example/model",
				"credentialRef": "model-key", "contextWindowLimit": 100000,
			},
			"artifacts": []any{map[string]any{"name": "report", "fileName": "report.md", "required": true}},
			"limits":    map[string]any{"maxSteps": 20, "deadlineAt": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)},
		},
		"credentials": map[string]string{"model-key": "secret-value-not-for-sqlite"},
	}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func request(t testing.TB, handler http.Handler, method, path string, body []byte, authorized bool) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if authorized {
		r.Header.Set("Authorization", "Bearer backend-token")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func openRoutes(t testing.TB, path string) (http.Handler, func()) {
	t.Helper()
	store, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewBackendServer("127.0.0.1:0", ServerSpec{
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
		SubmissionService: services.NewSubmissionService(
			services.SubmissionServiceSpec{
				Runs:        store,
				Submissions: sqlite.NewRunSubmissionStore(store),
				Artifacts:   artifactVerifier(t.TempDir()),
			},
		),
		APIToken: "backend-token",
	})
	if err != nil {
		store.Close()
		t.Fatal(err)
	}
	return handler, func() {
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAssignmentIsTypedIdempotentAndSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.sqlite")
	handler, closeStore := openRoutes(t, path)
	body := assignment(t, new("pi"))
	if got := request(t, handler, http.MethodPut, "/internal/v1/runs/run-1", body, false); got.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated assignment: %d", got.Code)
	}
	created := request(t, handler, http.MethodPut, "/internal/v1/runs/run-1", body, true)
	if created.Code != http.StatusAccepted {
		t.Fatalf("assignment: %d %s", created.Code, created.Body.String())
	}
	var response struct {
		Spec struct {
			Agent struct {
				Runner string `json:"runner"`
				Skills []struct {
					Archive struct {
						Path string `json:"path"`
					} `json:"archive"`
				} `json:"skills"`
			} `json:"agent"`
			Artifacts []struct {
				FileName string `json:"fileName"`
			} `json:"artifacts"`
		} `json:"spec"`
		Status struct {
			Phase              string `json:"phase"`
			SubmissionAttempts *int32 `json:"submissionAttempts"`
		} `json:"status"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Status.Phase != "preparing" ||
		response.Status.SubmissionAttempts == nil ||
		*response.Status.SubmissionAttempts != 0 ||
		response.Spec.Agent.Runner != "pi" ||
		len(response.Spec.Agent.Skills) != 1 ||
		response.Spec.Agent.Skills[0].Archive.Path != "/axernel/skill-bundles/review.zip" ||
		len(response.Spec.Artifacts) != 1 ||
		response.Spec.Artifacts[0].FileName != "report.md" {
		t.Fatalf("mapped run: %+v", response)
	}
	if bytes.Contains(created.Body.Bytes(), []byte("secret-value-not-for-sqlite")) {
		t.Fatal("response includes credentials")
	}
	closeStore()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(contents, []byte("secret-value-not-for-sqlite")) {
		t.Fatal("SQLite contains credentials")
	}

	handler, closeStore = openRoutes(t, path)
	defer closeStore()
	if got := request(
		t,
		handler,
		http.MethodGet,
		"/internal/v1/runs/run-1",
		nil,
		true,
	); got.Code != http.StatusOK ||
		!bytes.Contains(got.Body.Bytes(), []byte(`"phase":"preparing"`)) ||
		!bytes.Contains(got.Body.Bytes(), []byte(`"runner":"pi"`)) {
		t.Fatalf("read after restart: %d %s", got.Code, got.Body.String())
	}
	if got := request(t, handler, http.MethodPut, "/internal/v1/runs/run-1", body, true); got.Code != http.StatusOK {
		t.Fatalf("identical retry: %d %s", got.Code, got.Body.String())
	}
}

var _ = DescribeTable("rejecting an invalid runner in a run assignment",
	func(runner *string) {
		t := GinkgoTB()
		handler, closeStore := openRoutes(t, filepath.Join(t.TempDir(), "supervisor.sqlite"))
		DeferCleanup(closeStore)

		body := assignment(t, runner)
		response := request(t, handler, http.MethodPut, "/internal/v1/runs/run-1", body, true)
		Expect(response.Code).To(Equal(http.StatusBadRequest), response.Body.String())
	},
	Entry("when the runner is missing", nil),
	Entry("when the runner is empty", new("")),
	Entry("when the runner is unknown", new("unknown")),
)

func TestAssignmentRejectsChangedOrInvalidSpec(t *testing.T) {
	handler, closeStore := openRoutes(t, filepath.Join(t.TempDir(), "supervisor.sqlite"))
	defer closeStore()
	body := assignment(t, new("pi"))
	if got := request(t, handler, http.MethodPut, "/internal/v1/runs/run-1", body, true); got.Code != http.StatusAccepted {
		t.Fatalf("initial assignment: %d %s", got.Code, got.Body.String())
	}
	var value map[string]any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatal(err)
	}
	value["spec"].(map[string]any)["agent"].(map[string]any)["instructions"] = "Different instructions"
	changed, _ := json.Marshal(value)
	if got := request(t, handler, http.MethodPut, "/internal/v1/runs/run-1", changed, true); got.Code != http.StatusConflict {
		t.Fatalf("changed spec: %d %s", got.Code, got.Body.String())
	}
	delete(value["spec"].(map[string]any), "model")
	invalid, _ := json.Marshal(value)
	if got := request(t, handler, http.MethodPut, "/internal/v1/runs/run-2", invalid, true); got.Code != http.StatusBadRequest {
		t.Fatalf("invalid spec: %d %s", got.Code, got.Body.String())
	}
}

func TestAssignmentPreservesGatewayReferencesAttachmentsAndReply(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.sqlite")
	handler, closeStore := openRoutes(t, path)

	var body map[string]any
	if err := json.Unmarshal(assignment(t, new("pi")), &body); err != nil {
		t.Fatal(err)
	}
	spec := body["spec"].(map[string]any)
	spec["sessionId"] = "session-1"
	spec["input"] = map[string]any{
		"reply": map[string]any{
			"toRunId": "run-before", "answers": []any{map[string]any{"questionId": "which-repo", "value": "Stackdome/Axernel"}},
		},
		"attachments": []any{map[string]any{
			"name": "context", "path": "/workspace/inputs/context.txt", "mediaType": "text/plain",
			"sizeBytes": 7, "sha256": strings.Repeat("b", 64),
		}},
	}
	spec["mcpGateway"] = map[string]any{
		"url": "https://bifrost.example/mcp", "credentialRef": "gateway-key",
	}
	spec["environmentCredentials"] = map[string]any{"GH_TOKEN": map[string]any{"credentialRef": "github-key"}}
	body["credentials"] = map[string]any{
		"model-key":   "model-secret",
		"github-key":  "github-secret",
		"gateway-key": "gateway-secret",
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	created := request(t, handler, http.MethodPut, "/internal/v1/runs/run-reply", encoded, true)
	if created.Code != http.StatusAccepted {
		t.Fatalf("assignment: %d %s", created.Code, created.Body.String())
	}
	closeStore()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"model-secret", "github-secret", "gateway-secret"} {
		if bytes.Contains(contents, []byte(secret)) {
			t.Fatalf("SQLite contains secret %q", secret)
		}
	}
	handler, closeStore = openRoutes(t, path)
	defer closeStore()
	got := request(t, handler, http.MethodGet, "/internal/v1/runs/run-reply", nil, true)
	if got.Code != http.StatusOK {
		t.Fatalf("get: %d %s", got.Code, got.Body.String())
	}
	var response struct {
		Spec struct {
			SessionID string `json:"sessionId"`
			Input     struct {
				Reply struct {
					ToRunID string `json:"toRunId"`
				} `json:"reply"`
				Attachments []struct {
					Path string `json:"path"`
				} `json:"attachments"`
			} `json:"input"`
			MCPGateway struct {
				URL           string `json:"url"`
				CredentialRef string `json:"credentialRef"`
			} `json:"mcpGateway"`
			EnvironmentCredentials map[string]struct {
				CredentialRef string `json:"credentialRef"`
			} `json:"environmentCredentials"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(got.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Spec.SessionID != "session-1" || response.Spec.Input.Reply.ToRunID != "run-before" ||
		len(response.Spec.Input.Attachments) != 1 || response.Spec.Input.Attachments[0].Path != "/workspace/inputs/context.txt" ||
		response.Spec.MCPGateway.URL != "https://bifrost.example/mcp" ||
		response.Spec.MCPGateway.CredentialRef != "gateway-key" ||
		response.Spec.EnvironmentCredentials["GH_TOKEN"].CredentialRef != "github-key" {
		t.Fatalf("incomplete run specification: %s", got.Body.String())
	}
	for _, secret := range []string{"model-secret", "github-secret", "gateway-secret"} {
		if bytes.Contains(got.Body.Bytes(), []byte(secret)) {
			t.Fatalf("response includes secret %q", secret)
		}
	}
}
