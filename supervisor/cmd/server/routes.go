package server

import (
	"net/http"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/handlers"
)

const (
	submissionRoute    = "/internal/v1/runs/{runId}/submissions"
	submissionMCPRoute = "/internal/v1/runs/{runId}/attempts/{runAttempt}/mcp"
)

func (s *Server) routes() http.Handler {
	runs := handlers.NewRunHandler(s.spec.RunService)
	submissions := handlers.NewSubmissionHandler(s.spec.SubmissionService)
	streams := handlers.NewRunStreamHandler(handlers.RunStreamHandlerSpec{Runs: s.spec.RunService, Streams: s.spec.RunStreamService})
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /internal/v1/runs/{runId}", runs.Assign)
	mux.HandleFunc("GET /internal/v1/runs/{runId}", runs.Get)
	mux.HandleFunc("GET /internal/v1/runs/{runId}/checkpoint", runs.DownloadCheckpoint)
	mux.HandleFunc("GET /internal/v1/runs/{runId}/events", streams.Events)
	mux.HandleFunc("GET /internal/v1/runs/{runId}/audit", streams.Audit)
	mux.HandleFunc("GET /internal/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ready": true})
	})
	mux.HandleFunc("GET /internal/v1/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"state": "ready"})
	})
	mux.HandleFunc("GET "+submissionRoute, submissions.Get)
	mux.HandleFunc("POST "+submissionRoute, submissions.Submit)
	mux.HandleFunc(submissionMCPRoute, submissions.MCP)
	return mux
}
