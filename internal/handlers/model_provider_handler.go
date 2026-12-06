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

type ModelProviderHandlerSpec struct {
	ModelProviderService services.ModelProviderService
	Logger               logger.Logger
}

type modelProviderHandler struct {
	modelProviderService services.ModelProviderService
	logger               logger.Logger
}

func NewModelProviderHandler(spec ModelProviderHandlerSpec) *modelProviderHandler {
	return &modelProviderHandler{
		modelProviderService: spec.ModelProviderService,
		logger:               spec.Logger,
	}
}

func (h *modelProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	var request api.CreateModelProviderRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	provider, err := h.modelProviderService.CreateForOrganisation(
		ctx,
		orgID,
		converters.CreateModelProvider(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentModelProvider(*provider)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write model provider response: %v", err)
	}
}

func (h *modelProviderHandler) RotateCredentials(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.RotateModelProviderCredentialsRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	provider, err := h.modelProviderService.RotateCredentialsForOrganisation(
		ctx,
		params["orgId"],
		params["providerId"],
		converters.RotateModelProviderCredentials(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentModelProvider(*provider)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write model provider response: %v", err)
	}
}

func (h *modelProviderHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	provider, err := h.modelProviderService.GetForOrganisation(
		ctx,
		params["orgId"],
		params["providerId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentModelProvider(*provider)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write model provider response: %v", err)
	}
}

func (h *modelProviderHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	providers, err := h.modelProviderService.ListForOrganisation(ctx, orgID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentModelProviderList(providers)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write model provider list response: %v", err)
	}
}

func (h *modelProviderHandler) Rename(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.RenameModelProviderRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	provider, err := h.modelProviderService.RenameForOrganisation(
		ctx, params["orgId"], params["providerId"], request.Name,
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentModelProvider(*provider)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write model provider response: %v", err)
	}
}

func (h *modelProviderHandler) Retire(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	if err := h.modelProviderService.RetireForOrganisation(ctx, params["orgId"], params["providerId"]); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}
