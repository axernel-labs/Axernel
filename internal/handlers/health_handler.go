package handlers

import (
	"context"
	"net/http"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

const readinessTimeout = 2 * time.Second

type DatabasePinger interface {
	Ping(ctx context.Context) error
}

type HealthHandlerSpec struct {
	Database DatabasePinger
	Logger   logger.Logger
}

type healthHandler struct {
	database DatabasePinger
	logger   logger.Logger
}

type healthStatus struct {
	Status string `json:"status"`
}

func NewHealthHandler(spec HealthHandlerSpec) *healthHandler {
	return &healthHandler{database: spec.Database, logger: spec.Logger}
}

func (h *healthHandler) Live(w http.ResponseWriter, r *http.Request) {
	if err := writeJSON(w, http.StatusOK, healthStatus{Status: "ok"}); err != nil {
		h.logger.Error(r.Context(), "write liveness response: %v", err)
	}
}

func (h *healthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pingCtx, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()
	if err := h.database.Ping(pingCtx); err != nil {
		WriteError(ctx, w, h.logger, apperrors.DatabaseUnavailable(err))
		return
	}
	if err := writeJSON(w, http.StatusOK, healthStatus{Status: "ready"}); err != nil {
		h.logger.Error(ctx, "write readiness response: %v", err)
	}
}
