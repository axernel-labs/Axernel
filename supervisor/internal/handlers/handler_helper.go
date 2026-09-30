package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

func writeRunError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidAssignment):
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid run assignment")
	case errors.Is(err, stores.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Run ID already has a different specification")
	case errors.Is(err, stores.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Run not found")
	default:
		writeError(w, http.StatusServiceUnavailable, "unavailable", "Supervisor storage is unavailable")
	}
}

func writeSubmissionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrRunAttemptMismatch):
		writeError(w, http.StatusConflict, "conflict", "Submission does not belong to the current run attempt")
	case errors.Is(err, stores.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Run not found")
	default:
		writeError(w, http.StatusServiceUnavailable, "unavailable", "Submission could not be processed")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, api.APIError{Code: code, Message: message})
}
