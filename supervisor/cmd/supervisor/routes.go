package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	contract "github.com/Stackdome/Axernel-Strands/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/handlers"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

func newRoutes(runService services.RunService, submissionService services.SubmissionService, backendToken string) (http.Handler, error) {
	if runService == nil || submissionService == nil || backendToken == "" {
		return nil, errors.New("run service, submission service, and backend token are required")
	}
	document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
	if err != nil {
		return nil, err
	}
	if err := document.Validate(context.Background()); err != nil {
		return nil, err
	}
	document.Servers = nil
	validator, err := gorillamux.NewRouter(document)
	if err != nil {
		return nil, err
	}
	runs := handlers.NewRunHandler(runService)
	submissions := handlers.NewSubmissionHandler(submissionService)
	protected := http.NewServeMux()
	protected.HandleFunc("PUT /internal/v1/runs/{runId}", runs.Assign)
	protected.HandleFunc("GET /internal/v1/runs/{runId}", runs.Get)
	protected.HandleFunc("GET /internal/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ready": true})
	})
	protected.HandleFunc("GET /internal/v1/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"state": "ready"})
	})
	mux := http.NewServeMux()
	mux.HandleFunc("/internal/v1/runs/{runId}/attempts/{runAttempt}/mcp", submissions.MCP)
	mux.Handle("GET /internal/v1/runs/{runId}/submissions", validate(validator, http.HandlerFunc(submissions.Get)))
	mux.Handle("POST /internal/v1/runs/{runId}/submissions", validate(validator, http.HandlerFunc(submissions.Submit)))
	mux.Handle("/", authenticate(validate(validator, protected), backendToken))
	return mux, nil
}

func authenticate(next http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") ||
			subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"code": "unauthorized", "message": "Backend authentication is required"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func validate(validator routers.Router, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, params, err := validator.FindRoute(r)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if err := openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
			Request: r, PathParams: params, Route: route,
			Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		}); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"code": "invalid_request", "message": "Request does not match the supervisor API"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
