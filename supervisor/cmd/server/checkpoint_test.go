package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/checkpoints"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("downloading a run checkpoint", func() {
	ctx := context.Background()
	const path = "/internal/v1/runs/run-1/checkpoint"
	var store *sqlite.Store
	var service services.RunService
	var handler http.Handler
	var checkpoint models.RunCheckpoint
	var archive []byte

	BeforeEach(func() {
		directory := GinkgoT().TempDir()
		var err error
		store, err = sqlite.Open(ctx, filepath.Join(directory, "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		_, _, err = store.Create(ctx, models.Run{ID: "run-1", Status: models.RunStatus{RunAttempt: 2}})
		Expect(err).NotTo(HaveOccurred())
		service = services.NewRunService(services.RunServiceSpec{Runs: store})
		handler, err = NewBackendServer("127.0.0.1:0", ServerSpec{
			SupervisorService: services.NewSupervisorService(store),
			RunStreamService: services.NewRunStreamService(
				services.RunStreamServiceSpec{
					Runs:   store,
					Events: sqlite.NewRunEventStore(store),
					Audit:  sqlite.NewRunAuditStore(store),
				},
			),
			RunService:        service,
			SubmissionService: services.NewSubmissionService(services.SubmissionServiceSpec{Runs: store}),
			APIToken:          "supervisor-token",
		})
		Expect(err).NotTo(HaveOccurred())

		workspace := filepath.Join(directory, "workspace")
		sessions := filepath.Join(directory, "sessions")
		Expect(os.Mkdir(workspace, 0755)).To(Succeed())
		Expect(os.Mkdir(sessions, 0700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(workspace, "report.md"), []byte("Task result"), 0644)).To(Succeed())
		checkpoint, err = checkpoints.NewRunCapturer(checkpoints.RunCapturerSpec{
			WorkspaceDirectory: workspace, SessionDirectory: sessions,
			CheckpointDirectory: filepath.Join(directory, "checkpoints"),
			Capturer:            checkpoints.NewFilesystemCapturer(),
		}).Capture(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		archive, err = os.ReadFile(checkpoint.Path)
		Expect(err).NotTo(HaveOccurred())
	})

	download := func(path, token string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	expectError := func(response *httptest.ResponseRecorder, status int, code string) {
		Expect(response.Code).To(Equal(status))
		var body api.APIError
		Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
		Expect(body.Code).To(Equal(code))
	}

	It("streams the ready archive with its filename and byte length", func() {
		Expect(service.RecordCheckpointReady(ctx, "run-1", 2, checkpoint)).To(Succeed())
		response := download(path, "supervisor-token")
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.Bytes()).To(Equal(archive))
		Expect(response.Header().Get("Content-Type")).To(Equal("application/gzip"))
		Expect(response.Header().Get("Content-Length")).To(Equal(strconv.Itoa(len(archive))))
		Expect(response.Header().Get("Content-Disposition")).To(Equal("attachment; filename=run-1.tar.gz"))
		Expect(response.Header().Get("Cache-Control")).To(Equal("no-store"))
	})

	DescribeTable("requires authentication", func(token string) {
		Expect(service.RecordCheckpointReady(ctx, "run-1", 2, checkpoint)).To(Succeed())
		expectError(download(path, token), http.StatusUnauthorized, "unauthorized")
	}, Entry("missing token", ""), Entry("incorrect token", "wrong-token"))

	It("returns not_ready even if a file exists before readiness was recorded", func() {
		response := download(path, "supervisor-token")
		expectError(response, http.StatusNotFound, "not_ready")
		Expect(response.Header().Get("Cache-Control")).To(Equal("no-store"))
	})

	It("does not expose a checkpoint from an earlier attempt", func() {
		Expect(service.RecordCheckpointReady(ctx, "run-1", 1, checkpoint)).To(Succeed())
		expectError(download(path, "supervisor-token"), http.StatusNotFound, "not_ready")
	})

	It("returns not_ready while capture is in progress", func() {
		Expect(service.RecordCheckpointNotReady(ctx, "run-1", 2, models.RunCheckpointCapturingReason, "Capturing.")).To(Succeed())
		expectError(download(path, "supervisor-token"), http.StatusNotFound, "not_ready")
	})

	It("returns not_found for a missing run", func() {
		expectError(download("/internal/v1/runs/missing/checkpoint", "supervisor-token"), http.StatusNotFound, "not_found")
	})

	It("returns not_found when the published archive is missing", func() {
		Expect(service.RecordCheckpointReady(ctx, "run-1", 2, checkpoint)).To(Succeed())
		Expect(os.Remove(checkpoint.Path)).To(Succeed())
		expectError(download(path, "supervisor-token"), http.StatusNotFound, "not_found")
	})

	It("reports unavailable when readiness has no metadata", func() {
		Expect(store.UpdateStatus(ctx, "run-1", models.RunStatusUpdate{
			Conditions: []models.RunCondition{
				{Type: models.RunCheckpointReadyCondition, Status: models.RunConditionTrue, ObservedRunAttempt: 2},
			},
		})).To(Succeed())
		expectError(download(path, "supervisor-token"), http.StatusServiceUnavailable, "unavailable")
	})

	It("reports unavailable when the database cannot be read", func() {
		Expect(store.Close()).To(Succeed())
		expectError(download(path, "supervisor-token"), http.StatusServiceUnavailable, "unavailable")
	})

	It("supports byte-range downloads", func() {
		Expect(service.RecordCheckpointReady(ctx, "run-1", 2, checkpoint)).To(Succeed())
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer supervisor-token")
		request.Header.Set("Range", "bytes=0-9")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		Expect(response.Code).To(Equal(http.StatusPartialContent))
		Expect(response.Body.Bytes()).To(Equal(archive[:10]))
	})
})
