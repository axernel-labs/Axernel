package handlers

import (
	"encoding/json"
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/converters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
)

type RunHandler struct {
	service services.RunService
}

func NewRunHandler(service services.RunService) *RunHandler {
	return &RunHandler{service: service}
}

func (h *RunHandler) Assign(w http.ResponseWriter, r *http.Request) {
	var body api.AssignRunRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid assignment")
		return
	}
	assignment, err := converters.ToRunAssignment(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid assignment")
		return
	}
	run, created, err := h.service.Assign(r.Context(), r.PathValue("runId"), assignment)
	if err != nil {
		writeRunError(w, err)
		return
	}
	response, err := presenters.PresentRun(run)
	if err != nil {
		writeRunError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusAccepted
	}
	writeJSON(w, status, response)
}

func (h *RunHandler) Get(w http.ResponseWriter, r *http.Request) {
	details, err := h.service.GetDetails(r.Context(), r.PathValue("runId"))
	if err != nil {
		writeRunError(w, err)
		return
	}
	response, err := presenters.PresentRunDetails(details)
	if err != nil {
		writeRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *RunHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	accepted, run, err := h.service.RequestCancellation(r.Context(), r.PathValue("runId"))
	if err != nil {
		writeRunError(w, err)
		return
	}
	response, err := presenters.PresentRun(run)
	if err != nil {
		writeRunError(w, err)
		return
	}
	status := http.StatusOK
	if accepted && !run.Status.IsConditionTrue(models.RunCompletedCondition) {
		status = http.StatusAccepted
	}
	writeJSON(w, status, response)
}
