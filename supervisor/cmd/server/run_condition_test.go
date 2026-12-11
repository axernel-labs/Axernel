package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestServer(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor HTTP Server")
}

func artifactVerifier(root string) artifacts.ArtifactVerifier {
	return artifacts.NewFilesystemVerifier(artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{Root: root}))
}

var _ = Describe("reading a run awaiting credentials", func() {
	It("exposes credential changes and a recorded protocol failure", func() {
		ctx := context.Background()
		store, err := sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)

		spec := models.RunSpec{
			Input: models.RunInput{Data: json.RawMessage(`{"task":"report"}`)},
			Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)},
			Model: models.ModelSpec{CredentialRef: "model-key"},
		}
		_, created, err := store.Create(ctx, models.Run{
			ID: "run-1", Spec: spec, Status: models.RunStatus{},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())
		Expect(store.RecordCredentialsUnavailable(ctx, "run-1")).To(Succeed())

		service := services.NewRunService(
			services.RunServiceSpec{Runs: store, Submissions: sqlite.NewRunSubmissionStore(store), Queue: routeEnqueuer{}},
		)
		handler, err := NewBackendServer("127.0.0.1:0", ServerSpec{
			SupervisorService: services.NewSupervisorService(store),
			RunStreamService: services.NewRunStreamService(
				services.RunStreamServiceSpec{
					Runs:   store,
					Events: sqlite.NewRunEventStore(store),
					Audit:  sqlite.NewRunAuditStore(store),
				},
			),
			RunService: service,
			SubmissionService: services.NewSubmissionService(
				services.SubmissionServiceSpec{
					Runs:        store,
					Submissions: sqlite.NewRunSubmissionStore(store),
					Artifacts:   artifactVerifier(GinkgoT().TempDir()),
				},
			),
			APIToken: "backend-token",
		})
		Expect(err).NotTo(HaveOccurred())
		type condition struct {
			Type               string `json:"type"`
			Status             string `json:"status"`
			ObservedRunAttempt int    `json:"observedRunAttempt"`
			Reason             string `json:"reason"`
		}
		type runStatus struct {
			Phase      string             `json:"phase"`
			RunAttempt int                `json:"runAttempt"`
			Conditions []condition        `json:"conditions"`
			Failure    *models.RunFailure `json:"failure"`
		}
		getStatus := func() runStatus {
			request := httptest.NewRequest(http.MethodGet, "/internal/v1/runs/run-1", nil)
			request.Header.Set("Authorization", "Bearer backend-token")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			Expect(response.Code).To(Equal(http.StatusOK))
			var body struct {
				Status runStatus `json:"status"`
			}
			Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
			return body.Status
		}

		waiting := getStatus()
		Expect(waiting.Phase).To(Equal("preparing"))
		Expect(waiting.RunAttempt).To(Equal(0))
		Expect(waiting.Conditions).To(HaveLen(1))
		Expect(waiting.Conditions[0].Type).To(Equal(string(models.RunAwaitingCredentialsCondition)))
		Expect(waiting.Conditions[0].Status).To(Equal(string(models.RunConditionTrue)))
		Expect(waiting.Conditions[0].ObservedRunAttempt).To(Equal(0))

		_, created, err = service.Assign(ctx, "run-1", models.RunAssignment{
			Spec: spec, Credentials: map[string]string{"model-key": "secret"},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeFalse())
		ready := getStatus()
		Expect(ready.Conditions).To(HaveLen(1))
		Expect(ready.Conditions[0].Status).To(Equal(string(models.RunConditionFalse)))

		failure := models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: "session.ready has no session ID"}
		Expect(service.RecordFailure(ctx, "run-1", 0, failure)).To(Succeed())
		failed := getStatus()
		Expect(failed.Phase).To(Equal("failed"))
		Expect(failed.Failure).To(Equal(&failure))
		Expect(failed.Conditions).To(ContainElement(condition{
			Type: string(models.RunFailedCondition), Status: string(models.RunConditionTrue),
			ObservedRunAttempt: 0, Reason: string(models.RunFailureRunnerProtocol),
		}))
	})
})
