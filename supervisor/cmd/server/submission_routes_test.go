package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/handlers"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("submission HTTP endpoints", func() {
	var runnerHandler http.Handler
	var backendHandler http.Handler
	var store *sqlite.Store
	var submissions *sqlite.RunSubmissionStore
	var artifactDirectory string
	ctx := context.Background()
	const path = "/internal/v1/runs/run-1/submissions"
	const result = `{"kind":"result","value":{"summary":"Done"}}`

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		submissions = sqlite.NewRunSubmissionStore(store)
		artifactDirectory = GinkgoT().TempDir()
		Expect(os.Mkdir(filepath.Join(artifactDirectory, "run-1"), 0700)).To(Succeed())
		_, _, err = store.Create(ctx, models.Run{
			ID: "run-1", Status: models.RunStatus{RunAttempt: 1},
			Spec: models.RunSpec{
				Agent: models.AgentSpec{
					OutputSchema: json.RawMessage(
						`{"type":"object","properties":{"summary":{"type":"string"}},` +
							`"required":["summary"],"additionalProperties":false}`,
					),
				},
				Artifacts: []models.ArtifactRequirement{{Name: "report", FileName: "report.md", Required: true}},
			},
		})
		Expect(err).NotTo(HaveOccurred())
		service := services.NewSubmissionService(services.SubmissionServiceSpec{
			Runs: store, Submissions: submissions, Artifacts: artifactVerifier(artifactDirectory),
		})
		spec := ServerSpec{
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
		}
		runnerHandler, err = NewRunnerServer("127.0.0.1:0", spec)
		Expect(err).NotTo(HaveOccurred())
		backendHandler, err = NewBackendServer("127.0.0.1:0", spec)
		Expect(err).NotTo(HaveOccurred())
	})

	post := func(url, body, attempt string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if attempt != "" {
			req.Header.Set(handlers.SubmissionRunAttemptHeader, attempt)
		}
		response := httptest.NewRecorder()
		runnerHandler.ServeHTTP(response, req)
		return response
	}

	get := func(url string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		response := httptest.NewRecorder()
		runnerHandler.ServeHTTP(response, req)
		return response
	}

	It("returns conflict for a completed run without an accepted submission", func() {
		runs := services.NewRunService(services.RunServiceSpec{Runs: store})
		Expect(runs.RecordCompletedWithInterruption(ctx, "run-1", 1, "Runner cancelled.")).To(Succeed())
		response := post(path, result, "1")
		Expect(response.Code).To(Equal(http.StatusConflict))
		var failure api.APIError
		Expect(json.Unmarshal(response.Body.Bytes(), &failure)).To(Succeed())
		Expect(failure.Code).To(Equal("conflict"))
		Expect(failure.Message).To(ContainSubstring("Run processing is complete"))
		Expect(get(path).Code).To(Equal(http.StatusOK))
		stored, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(BeZero())
	})

	It("reads the output contract without credentials or changing the counter", func() {
		for range 2 {
			response := get(path)
			Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
			Expect(response.Body.Bytes()).To(MatchJSON(`{
    "outputSchema":{"type":"object",` +
				`"properties":{"summary":{"type":"string"}},"required":["summary"],` +
				`"additionalProperties":false},
    "maxAttempts":20,"submissionAttempts":0
   }`))
		}
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.SubmissionAttempts).To(BeZero())
	})

	It("returns the counter after rejection and the stored outcome after acceptance", func() {
		Expect(post(path, result, "1").Code).To(Equal(http.StatusOK))
		response := get(path)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var state api.SubmissionState
		Expect(json.Unmarshal(response.Body.Bytes(), &state)).To(Succeed())
		Expect(state.SubmissionAttempts).To(Equal(int32(1)))
		Expect(state.Submission).To(BeNil())
		Expect(response.Body.String()).NotTo(ContainSubstring(`"errors"`))

		Expect(os.WriteFile(filepath.Join(artifactDirectory, "run-1", "report.md"), nil, 0600)).To(Succeed())
		Expect(post(path, result, "1").Code).To(Equal(http.StatusOK))
		for range 2 {
			response = get(path)
			Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
			Expect(json.Unmarshal(response.Body.Bytes(), &state)).To(Succeed())
			Expect(state.SubmissionAttempts).To(Equal(int32(2)))
			Expect(state.Submission).NotTo(BeNil())
			encoded, err := json.Marshal(state.Submission)
			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(
				`{"kind":"result","value":{"summary":"Done"},"artifacts":[{"name":"report","fileName":"report.md"}]}`,
			))
		}
		run, err := store.Get(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Status.SubmissionAttempts).To(Equal(2))
	})

	It("does not return an earlier attempt's accepted outcome", func() {
		Expect(post(path, `{"kind":"unable_to_complete","reason":"Unavailable"}`, "1").Code).To(Equal(http.StatusOK))
		Expect(store.IncrementRunAttempt(ctx, "run-1")).To(Succeed())
		response := get(path)
		Expect(response.Code).To(Equal(http.StatusOK))
		var state api.SubmissionState
		Expect(json.Unmarshal(response.Body.Bytes(), &state)).To(Succeed())
		Expect(state.Submission).To(BeNil())
		Expect(state.SubmissionAttempts).To(BeZero())
	})

	It("returns not found when reading an unknown run", func() {
		Expect(get("/internal/v1/runs/missing/submissions").Code).To(Equal(http.StatusNotFound))
	})

	It("returns unavailable when submission state cannot be read", func() {
		Expect(store.Close()).To(Succeed())
		response := get(path)
		Expect(response.Code).To(Equal(http.StatusServiceUnavailable))
		Expect(response.Body.Bytes()).To(MatchJSON(`{"code":"unavailable","message":"Submission could not be processed"}`))
	})

	It("returns artifact rejection feedback, then accepts a repair without backend authentication", func() {
		response := post(path, result, "1")
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var feedback api.SubmissionFeedback
		Expect(json.Unmarshal(response.Body.Bytes(), &feedback)).To(Succeed())
		Expect(feedback.Accepted).To(BeFalse())
		Expect(feedback.Attempt).To(Equal(int32(1)))
		Expect(feedback.AttemptsRemaining).To(Equal(int32(19)))
		Expect(feedback.Errors).To(Equal([]string{`Required artifact "report" is missing at "report.md".`}))
		saved, err := submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())

		Expect(os.WriteFile(filepath.Join(artifactDirectory, "run-1", "report.md"), nil, 0600)).To(Succeed())
		response = post(path, result, "1")
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(response.Body.Bytes()).To(MatchJSON(`{
   "attempt":2,"accepted":true,"errors":[],"attemptsRemaining":18,
   "submission":{"kind":"result","value":{"summary":"Done"},` +
			`"artifacts":[{"name":"report","fileName":"report.md"}]}
  }`))
		saved, err = submissions.Get(ctx, "run-1", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Submission.Result.Value).To(MatchJSON(`{"summary":"Done"}`))
	})

	It("returns output-schema rejection as feedback rather than an HTTP error", func() {
		response := post(path, `{"kind":"result","value":{"summary":42}}`, "1")
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var feedback api.SubmissionFeedback
		Expect(json.Unmarshal(response.Body.Bytes(), &feedback)).To(Succeed())
		Expect(feedback.Accepted).To(BeFalse())
		Expect(feedback.Errors).To(HaveLen(1))
		Expect(feedback.Errors[0]).To(ContainSubstring("summary"))
	})

	DescribeTable("accepts alternative outcomes without requiring finished artifacts",
		func(body string) {
			response := post(path, body, "1")
			Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
			var feedback api.SubmissionFeedback
			Expect(json.Unmarshal(response.Body.Bytes(), &feedback)).To(Succeed())
			Expect(feedback.Accepted).To(BeTrue())
			Expect(feedback.Submission).NotTo(BeNil())
		},
		Entry("needs input", `{"kind":"needs_input","questions":[{"id":"repo","prompt":"Which repository?"}]}`),
		Entry("unable to complete", `{"kind":"unable_to_complete","reason":"Resource unavailable"}`),
	)

	DescribeTable("rejects missing or invalid attempt headers without counting a submission",
		func(attempt string) {
			response := post(path, result, attempt)
			Expect(response.Code).To(Equal(http.StatusBadRequest))
			stored, err := store.Get(ctx, "run-1")
			Expect(err).NotTo(HaveOccurred())
			Expect(stored.Status.SubmissionAttempts).To(BeZero())
		},
		Entry("missing", ""), Entry("not a number", "abc"), Entry("zero", "0"), Entry("negative", "-1"), Entry("fraction", "1.5"),
	)

	It("rejects a previous execution attempt", func() {
		Expect(store.IncrementRunAttempt(ctx, "run-1")).To(Succeed())
		response := post(path, result, "1")
		Expect(response.Code).To(Equal(http.StatusConflict))
		Expect(
			response.Body.Bytes(),
		).To(MatchJSON(`{"code":"conflict","message":"Submission does not belong to the current run attempt"}`))
	})

	It("reports an unknown run", func() {
		response := post("/internal/v1/runs/missing/submissions", result, "1")
		Expect(response.Code).To(Equal(http.StatusNotFound))
	})

	DescribeTable("rejects malformed submission envelopes",
		func(body string) {
			response := post(path, body, "1")
			Expect(response.Code).To(Equal(http.StatusBadRequest))
		},
		Entry("invalid JSON", `{`),
		Entry("unknown kind", `{"kind":"unknown","reason":"Unavailable"}`),
		Entry("missing result value", `{"kind":"result"}`),
	)

	It("returns unavailable for a storage failure", func() {
		Expect(store.Close()).To(Succeed())
		response := post(path, result, "1")
		Expect(response.Code).To(Equal(http.StatusServiceUnavailable))
		Expect(response.Body.Bytes()).To(MatchJSON(`{"code":"unavailable","message":"Submission could not be processed"}`))
	})

	DescribeTable("requires a token for backend and submission routes on the backend listener",
		func(method, url string) {
			response := httptest.NewRecorder()
			backendHandler.ServeHTTP(response, httptest.NewRequest(method, url, nil))
			Expect(response.Code).To(Equal(http.StatusUnauthorized))
		},
		Entry("read run", http.MethodGet, "/internal/v1/runs/run-1"),
		Entry("assign run", http.MethodPut, "/internal/v1/runs/run-1"),
		Entry("health", http.MethodGet, "/internal/v1/health"),
		Entry("status", http.MethodGet, "/internal/v1/status"),
		Entry("read submissions", http.MethodGet, path),
		Entry("submit", http.MethodPost, path),
		Entry("submission DELETE", http.MethodDelete, path),
	)
})
