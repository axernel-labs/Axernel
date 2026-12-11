package handlers

import (
	"net/http"
	"net/url"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/converters"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

const (
	mcpConsentPagePath    = "/mcp-consent"
	mcpConsentGranted     = "granted"
	mcpConsentFailed      = "failed"
	mcpConsentUnavailable = "unavailable"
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

func (h *mcpAuthorizationHandler) GetClientMetadata(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	document, err := h.mcpAuthorizationService.GetOAuthClientMetadata(ctx)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if err := writeJSON(w, http.StatusOK, document); err != nil {
		h.logger.Error(ctx, "write MCP OAuth client metadata: %v", err)
	}
}

func (h *mcpAuthorizationHandler) ForwardOAuthCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	result, err := h.mcpAuthorizationService.ForwardOAuthCallback(ctx, r.URL.RawQuery)
	switch {
	case bifrost.IsRejected(err):
		h.logger.Warn(ctx, "forward MCP OAuth callback: %v", err)
		h.redirectToMCPConsent(w, r, mcpConsentFailed)
	case apperrors.IsNotFound(err):
		h.logger.Warn(ctx, "forward MCP OAuth callback: %v", err)
		h.redirectToMCPConsent(w, r, mcpConsentUnavailable)
	case err != nil:
		h.logger.Error(ctx, "forward MCP OAuth callback: %v", err)
		h.redirectToMCPConsent(w, r, mcpConsentUnavailable)
	case result == bifrost.MCPOAuthCallbackSucceeded:
		h.redirectToMCPConsent(w, r, mcpConsentGranted)
	default:
		h.redirectToMCPConsent(w, r, mcpConsentFailed)
	}
}

func (h *mcpAuthorizationHandler) redirectToMCPConsent(w http.ResponseWriter, r *http.Request, result string) {
	http.Redirect(w, r, mcpConsentPagePath+"?result="+url.QueryEscape(result), http.StatusFound)
}

func (h *mcpAuthorizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.CreateMCPAuthorizationRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	authorization, err := h.mcpAuthorizationService.Create(
		ctx,
		params["projectId"],
		params["connectionId"],
		converters.ConvertCreateMCPAuthorizationRequest(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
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
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	authorization, err := h.mcpAuthorizationService.ReplaceHeaders(
		ctx,
		params["projectId"],
		params["authorizationId"],
		converters.ConvertReplaceMCPAuthorizationHeadersRequest(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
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
		WriteError(ctx, w, h.logger, err)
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
		WriteError(ctx, w, h.logger, err)
		return
	}

	authorizations, err := h.mcpAuthorizationService.List(
		ctx,
		params["projectId"],
		params["connectionId"],
		listParams,
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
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
		WriteError(ctx, w, h.logger, err)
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
		WriteError(ctx, w, h.logger, err)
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
		WriteError(ctx, w, h.logger, err)
		return
	}
	if !completed {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
