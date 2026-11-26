package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("supervisor status and health", func() {
	ctx := context.Background()
	var store *sqlite.Store
	var runs services.RunService
	var handler http.Handler

	BeforeEach(func() {
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		runs = services.NewRunService(services.RunServiceSpec{Runs: store})
		handler, err = NewBackendServer("127.0.0.1:0", ServerSpec{
			APIToken:          "supervisor-token",
			SupervisorService: services.NewSupervisorService(store),
			RunService:        runs,
			RunStreamService: services.NewRunStreamService(services.RunStreamServiceSpec{
				Runs: store, Events: sqlite.NewRunEventStore(store), Audit: sqlite.NewRunAuditStore(store),
			}),
			SubmissionService: services.NewSubmissionService(services.SubmissionServiceSpec{Runs: store}),
		})
		Expect(err).NotTo(HaveOccurred())
	})

	status := func(token string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/internal/v1/status", nil)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	createRun := func(id string, conditions ...models.RunCondition) {
		_, _, err := store.Create(ctx, models.Run{ID: id, Status: models.RunStatus{RunAttempt: 2, Conditions: conditions}})
		Expect(err).NotTo(HaveOccurred())
	}

	It("is ready when no run exists", func() {
		response := status("supervisor-token")
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(MatchJSON(`{"state":"ready"}`))
		Expect(response.Header().Get("Cache-Control")).To(Equal("no-store"))
	})

	DescribeTable(
		"is busy until current-attempt processing completes",
		func(conditions []models.RunCondition) {
			createRun("run-1", conditions...)
			response := status("supervisor-token")
			Expect(response.Code).To(Equal(http.StatusOK))
			Expect(response.Body.String()).To(MatchJSON(`{"state":"busy","activeRunId":"run-1"}`))
		},
		Entry("preparing", nil),
		Entry(
			"awaiting credentials",
			[]models.RunCondition{
				{Type: models.RunAwaitingCredentialsCondition, Status: models.RunConditionTrue, ObservedRunAttempt: 2},
			},
		),
		Entry(
			"running",
			[]models.RunCondition{
				{Type: models.RunExecutionStartedCondition, Status: models.RunConditionTrue, ObservedRunAttempt: 2},
			},
		),
		Entry("execution completed, checkpoint unfinished", []models.RunCondition{
			{Type: models.RunExecutionCompletedCondition, Status: models.RunConditionTrue, ObservedRunAttempt: 2},
			{
				Type:               models.RunCheckpointReadyCondition,
				Status:             models.RunConditionFalse,
				ObservedRunAttempt: 2,
				Reason:             models.RunCheckpointCapturingReason,
			},
		}),
		Entry("checkpoint capture failed", []models.RunCondition{
			{Type: models.RunExecutionCompletedCondition, Status: models.RunConditionTrue, ObservedRunAttempt: 2},
			{
				Type:               models.RunCheckpointReadyCondition,
				Status:             models.RunConditionFalse,
				ObservedRunAttempt: 2,
				Reason:             models.RunCheckpointCaptureFailedReason,
			},
		}),
		Entry(
			"only an earlier attempt completed",
			[]models.RunCondition{{Type: models.RunCompletedCondition, Status: models.RunConditionTrue, ObservedRunAttempt: 1}},
		),
	)

	It("becomes ready after processing completes", func() {
		createRun("run-1")
		Expect(runs.RecordProcessingCompleted(ctx, "run-1", 2)).To(Succeed())
		Expect(status("supervisor-token").Body.String()).To(MatchJSON(`{"state":"ready"}`))
	})

	It("becomes ready after a terminal failure is fully processed", func() {
		createRun("run-1")
		Expect(
			runs.RecordCompletedWithFailure(
				ctx,
				"run-1",
				2,
				models.RunFailure{Code: models.RunFailureDeadlineExceeded, Message: "Deadline exceeded."},
			),
		).To(Succeed())
		Expect(status("supervisor-token").Body.String()).To(MatchJSON(`{"state":"ready"}`))
	})

	It("ignores completed runs when identifying the active run", func() {
		createRun("old-run")
		Expect(runs.RecordProcessingCompleted(ctx, "old-run", 2)).To(Succeed())
		createRun("new-run")
		Expect(status("supervisor-token").Body.String()).To(MatchJSON(`{"state":"busy","activeRunId":"new-run"}`))
	})

	It("returns unavailable instead of ready when storage cannot be read", func() {
		Expect(store.Close()).To(Succeed())
		response := status("supervisor-token")
		Expect(response.Code).To(Equal(http.StatusServiceUnavailable))
		var failure api.APIError
		Expect(json.Unmarshal(response.Body.Bytes(), &failure)).To(Succeed())
		Expect(failure.Code).To(Equal("unavailable"))
	})

	DescribeTable("requires the supervisor token", func(token string) {
		Expect(status(token).Code).To(Equal(http.StatusUnauthorized))
	}, Entry("missing", ""), Entry("incorrect", "wrong-token"))
	Describe("health", func() {
		health := func(token string) *httptest.ResponseRecorder {
			request := httptest.NewRequest(http.MethodGet, "/internal/v1/health", nil)
			if token != "" {
				request.Header.Set("Authorization", "Bearer "+token)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			return response
		}

		It("is healthy when SQLite is reachable", func() {
			response := health("supervisor-token")
			Expect(response.Code).To(Equal(http.StatusOK))
			Expect(response.Body.String()).To(MatchJSON(`{"ready":true}`))
			Expect(response.Header().Get("Cache-Control")).To(Equal("no-store"))
		})

		It("remains healthy while a run is active", func() {
			createRun("run-1")
			response := health("supervisor-token")
			Expect(response.Code).To(Equal(http.StatusOK))
			Expect(response.Body.String()).To(MatchJSON(`{"ready":true}`))
		})

		It("is unavailable when SQLite is closed", func() {
			Expect(store.Close()).To(Succeed())
			response := health("supervisor-token")
			Expect(response.Code).To(Equal(http.StatusServiceUnavailable))
			Expect(response.Body.String()).To(MatchJSON(`{"ready":false}`))
		})

		DescribeTable("requires authentication", func(token string) {
			Expect(health(token).Code).To(Equal(http.StatusUnauthorized))
		}, Entry("missing token", ""), Entry("incorrect token", "incorrect"))
	})

})
