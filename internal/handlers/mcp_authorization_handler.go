package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/converters"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

type MCPAuthorizationHandlerSpec struct {
	MCPAuthorizationService services.MCPAuthorizationService
	Logger                  logger.Logger
}

type mcpAuthorizationHandler struct {
	mcpAuthorizationService services.MCPAuthorizationService
	logger                  logger.Logger
}

func NewMCPAuthorizationHandler(spec MCPAuthorizationHandlerSpec) *mcpAuthorizationHandler {
	return &mcpAuthorizationHandler{
		mcpAuthorizationService: spec.MCPAuthorizationService,
		logger:                  spec.Logger,
	}
}

func (h *mcpAuthorizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.CreateMCPAuthorizationRequest
	if err := decodeRequest(r, &request); err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	authorization, err := h.mcpAuthorizationService.Create(
		ctx,
		params["projectId"],
		params["connectionId"],
		converters.ConvertCreateMCPAuthorizationRequest(request),
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPAuthorization(*authorization)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write MCP authorization response: %v", err)
	}
}

func (h *mcpAuthorizationHandler) ReplaceHeaders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.ReplaceMCPAuthorizationHeadersRequest
	if err := decodeRequest(r, &request, "headers"); err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	authorization, err := h.mcpAuthorizationService.ReplaceHeaders(
		ctx,
		params["projectId"],
		params["authorizationId"],
		converters.ConvertReplaceMCPAuthorizationHeadersRequest(request),
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPAuthorization(*authorization)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP authorization header replacement response: %v", err)
	}
}

func (h *mcpAuthorizationHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	authorization, err := h.mcpAuthorizationService.Get(
		ctx,
		params["projectId"],
		params["authorizationId"],
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPAuthorization(*authorization)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP authorization response: %v", err)
	}
}

func (h *mcpAuthorizationHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	listParams, err := parseListParams(r)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	authorizations, err := h.mcpAuthorizationService.List(
		ctx,
		params["projectId"],
		params["connectionId"],
		listParams,
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPAuthorizationList(authorizations)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP authorization list response: %v", err)
	}
}

func (h *mcpAuthorizationHandler) Verify(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	authorization, err := h.mcpAuthorizationService.Verify(
		ctx,
		params["projectId"],
		params["authorizationId"],
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPAuthorization(*authorization)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP authorization verification response: %v", err)
	}
}

func (h *mcpAuthorizationHandler) Connect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	result, err := h.mcpAuthorizationService.Connect(
		ctx,
		params["projectId"],
		params["authorizationId"],
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPAuthorizationConnectResult(*result)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP authorization connect response: %v", err)
	}
}

func (h *mcpAuthorizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	completed, err := h.mcpAuthorizationService.Delete(
		ctx,
		params["projectId"],
		params["authorizationId"],
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}
	if !completed {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
