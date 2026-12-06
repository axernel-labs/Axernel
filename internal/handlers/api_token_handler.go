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

type APITokenHandlerSpec struct {
	APITokenService services.APITokenService
	Logger          logger.Logger
}

type apiTokenHandler struct {
	apiTokens services.APITokenService
	logger    logger.Logger
}

func NewAPITokenHandler(spec APITokenHandlerSpec) *apiTokenHandler {
	return &apiTokenHandler{
		apiTokens: spec.APITokenService,
		logger:    spec.Logger,
	}
}

func (h *apiTokenHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.CreateAPITokenRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	input, err := converters.ConvertCreateAPITokenRequest(request)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	created, err := h.apiTokens.Create(ctx, mux.Vars(r)["orgId"], input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusCreated, presenters.PresentCreatedAPIToken(*created)); err != nil {
		h.logger.Error(ctx, "write created api token response: %v", err)
	}
}

func (h *apiTokenHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	tokens, err := h.apiTokens.List(ctx, mux.Vars(r)["orgId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentAPITokenList(tokens)); err != nil {
		h.logger.Error(ctx, "write api token list response: %v", err)
	}
}

func (h *apiTokenHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	if err := h.apiTokens.Revoke(ctx, vars["orgId"], vars["tokenId"]); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *apiTokenHandler) ListGrantable(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	grants, err := h.apiTokens.ListGrantable(ctx)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentAPITokenGrants(grants)); err != nil {
		h.logger.Error(ctx, "write api token grants response: %v", err)
	}
}
