package server

import (
	"net/http"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/handlers"
)

const (
	submissionRoute    = "/internal/v1/runs/{runId}/submissions"
	submissionMCPRoute = "/internal/v1/runs/{runId}/attempts/{runAttempt}/mcp"
)

func backendRoutes(spec ServerSpec) http.Handler {
	supervisor := handlers.NewSupervisorHandler(spec.SupervisorService)
	runs := handlers.NewRunHandler(spec.RunService)
	streams := handlers.NewRunStreamHandler(
		handlers.RunStreamHandlerSpec{Runs: spec.RunService, Streams: spec.RunStreamService},
	)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /internal/v1/runs/{runId}", runs.Assign)
	mux.HandleFunc("GET /internal/v1/runs/{runId}", runs.Get)
	mux.HandleFunc("POST /internal/v1/runs/{runId}/cancel", runs.Cancel)
	mux.HandleFunc("GET /internal/v1/runs/{runId}/checkpoint", runs.DownloadCheckpoint)
	mux.HandleFunc("GET /internal/v1/runs/{runId}/events", streams.Events)
	mux.HandleFunc("GET /internal/v1/runs/{runId}/audit", streams.Audit)
	mux.HandleFunc("GET /internal/v1/health", supervisor.Health)
	mux.HandleFunc("GET /internal/v1/status", supervisor.Status)
	return mux
}

// The runner's submission routes carry no token, so they are served on a
// loopback-only listener: other sandboxes on the network cannot reach them.
func runnerRoutes(spec ServerSpec) http.Handler {
	submissions := handlers.NewSubmissionHandler(spec.SubmissionService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+submissionRoute, submissions.Get)
	mux.HandleFunc("POST "+submissionRoute, submissions.Submit)
	mux.HandleFunc(submissionMCPRoute, submissions.MCP)
	return mux
}
