package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/converters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/submissionmcp"
)

const SubmissionRunAttemptHeader = "X-Axernel-Run-Attempt"

type SubmissionHandler struct {
	service services.SubmissionService
}

func NewSubmissionHandler(service services.SubmissionService) *SubmissionHandler {
	return &SubmissionHandler{service: service}
}

func (h *SubmissionHandler) Get(w http.ResponseWriter, r *http.Request) {
	run, submission, err := h.service.Get(r.Context(), r.PathValue("runId"))
	if err != nil {
		writeSubmissionError(w, err)
		return
	}
	response, err := presenters.PresentSubmissionState(run, submission)
	if err != nil {
		writeSubmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *SubmissionHandler) Submit(w http.ResponseWriter, r *http.Request) {
	runAttempt, err := strconv.Atoi(r.Header.Get(SubmissionRunAttemptHeader))
	if err != nil || runAttempt < 1 {
		writeError(w, http.StatusBadRequest, "invalid_request", "A positive run attempt is required")
		return
	}
	var body api.SubmissionCandidate
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid submission")
		return
	}
	candidate, err := converters.ToSubmissionCandidate(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid submission")
		return
	}
	acceptedSubmission, attempt, problems, err := h.service.Submit(r.Context(), r.PathValue("runId"), runAttempt, candidate)
	if err != nil {
		writeSubmissionError(w, err)
		return
	}
	response := presenters.PresentSubmissionFeedback(acceptedSubmission, attempt, problems)
	writeJSON(w, http.StatusOK, response)
}

func (h *SubmissionHandler) MCP(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("runId")
	runAttempt, err := strconv.Atoi(r.PathValue("runAttempt"))
	if err != nil || runAttempt < 1 {
		writeError(w, http.StatusBadRequest, "invalid_request", "A positive run attempt is required")
		return
	}
	run, _, err := h.service.Get(r.Context(), runID)
	if err != nil {
		writeSubmissionError(w, err)
		return
	}
	if run.Status.RunAttempt != runAttempt {
		writeSubmissionError(w, services.ErrRunAttemptMismatch)
		return
	}
	handler, err := submissionmcp.NewHandler(submissionmcp.HandlerSpec{
		RunID: runID, RunAttempt: runAttempt,
		OutputSchema: run.Spec.Agent.OutputSchema, Service: h.service,
	})
	if err != nil {
		writeSubmissionError(w, err)
		return
	}
	handler.ServeHTTP(w, r)
}
