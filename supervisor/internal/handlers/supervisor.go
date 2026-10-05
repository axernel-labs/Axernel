package handlers

import (
	"net/http"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
)

type SupervisorHandler struct {
	service services.SupervisorService
}

func NewSupervisorHandler(service services.SupervisorService) *SupervisorHandler {
	return &SupervisorHandler{service: service}
}

func (h *SupervisorHandler) Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	activeRunID, err := h.service.ActiveRunID(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", "Supervisor status is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, presenters.PresentSupervisorStatus(activeRunID))
}
