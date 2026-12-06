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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reading a run's accepted submission", func() {
	DescribeTable(
		"includes only the current attempt's submission",
		func(saved *models.AcceptedSubmission, savedAttempt int, expected string) {
			ctx := context.Background()
			store, err := sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(store.Close)
			submissions := sqlite.NewRunSubmissionStore(store)
			_, _, err = store.Create(ctx, models.Run{
				ID: "run-1",
				Spec: models.RunSpec{
					Input: models.RunInput{Data: json.RawMessage(`{"task":"report"}`)},
					Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)},
				},
				Status: models.RunStatus{RunAttempt: 2},
			})
			Expect(err).NotTo(HaveOccurred())
			if saved != nil {
				_, err = submissions.Create(
					ctx,
					models.RunSubmission{RunID: "run-1", RunAttempt: savedAttempt, Submission: *saved},
				)
				Expect(err).NotTo(HaveOccurred())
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
					services.RunServiceSpec{Runs: store, Submissions: submissions, Queue: routeEnqueuer{}},
				),
				SubmissionService: services.NewSubmissionService(
					services.SubmissionServiceSpec{
						Runs:        store,
						Submissions: submissions,
						Artifacts:   artifacts.NewFilesystemVerifier(GinkgoT().TempDir()),
					},
				),
				APIToken: "supervisor-token",
			})
			Expect(err).NotTo(HaveOccurred())
			request := httptest.NewRequest(http.MethodGet, "/internal/v1/runs/run-1", nil)
			request.Header.Set("Authorization", "Bearer supervisor-token")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			Expect(response.Code).To(Equal(http.StatusOK))
			var body struct {
				Status map[string]json.RawMessage `json:"status"`
			}
			Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
			if expected == "" {
				Expect(body.Status).NotTo(HaveKey("submission"))
			} else {
				Expect(body.Status["submission"]).To(MatchJSON(expected))
			}
		},
		Entry("no accepted submission", nil, 0, ""),
		Entry("result with verified artifacts", &models.AcceptedSubmission{Result: &models.AcceptedResult{
			Value:             json.RawMessage(`{"summary":"done","count":9007199254740993}`),
			VerifiedArtifacts: []models.VerifiedArtifact{{Name: "report", FileName: "report.md", MediaType: "text/markdown"}},
		}}, 2, `{"kind":"result","value":{"summary":"done","count":9007199254740993},`+
			`"artifacts":[{"name":"report","fileName":"report.md","mediaType":"text/markdown"}]}`),
		Entry("needs input", &models.AcceptedSubmission{NeedsInput: &models.NeedsInputSubmission{
			Questions: []models.SubmissionQuestion{{ID: "repository", Prompt: "Which repository?"}},
		}}, 2, `{"kind":"needs_input","questions":[{"id":"repository","prompt":"Which repository?"}]}`),
		Entry(
			"unable to complete",
			&models.AcceptedSubmission{UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Repository unavailable"}},
			2,
			`{"kind":"unable_to_complete","reason":"Repository unavailable"}`,
		),
		Entry(
			"previous attempt is excluded",
			&models.AcceptedSubmission{UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Old outcome"}},
			1,
			"",
		),
	)
})
