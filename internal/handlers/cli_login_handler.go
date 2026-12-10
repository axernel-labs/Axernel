package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/converters"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

type CLILoginHandlerSpec struct {
	CLILoginService services.CLILoginService
	Logger          logger.Logger
}

type cliLoginHandler struct {
	service services.CLILoginService
	logger  logger.Logger
}

func NewCLILoginHandler(spec CLILoginHandlerSpec) *cliLoginHandler {
	return &cliLoginHandler{
		service: spec.CLILoginService,
		logger:  spec.Logger,
	}
}

func (h *cliLoginHandler) Start(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")

	started, err := h.service.Start(ctx)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	response := api.CLILoginStartResponse{
		UserCode:         started.UserCode,
		DeviceCode:       started.DeviceCode,
		VerificationPath: "/cli/approve",
		ExpiresIn:        started.ExpiresIn,
		PollInterval:     started.PollInterval,
	}
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write CLI login start response: %v", err)
	}
}

func (h *cliLoginHandler) Collect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")

	var request api.CollectCLILoginRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	created, err := h.service.Collect(ctx, request.DeviceCode)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if created == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentCreatedAPIToken(*created)); err != nil {
		h.logger.Error(ctx, "write CLI login collection response: %v", err)
	}
}

func (h *cliLoginHandler) Approve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.ApproveCLILoginRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	scope, err := converters.ConvertCLILoginScope(request.Scope)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := h.service.Approve(ctx, request.UserCode, scope); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *cliLoginHandler) Decline(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.DeclineCLILoginRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := h.service.Decline(ctx, request.UserCode); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
