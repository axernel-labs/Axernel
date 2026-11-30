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

type ConfiguredModelHandlerSpec struct {
	ConfiguredModelService services.ConfiguredModelService
	Logger                 logger.Logger
}

type configuredModelHandler struct {
	configuredModelService services.ConfiguredModelService
	logger                 logger.Logger
}

func NewConfiguredModelHandler(spec ConfiguredModelHandlerSpec) *configuredModelHandler {
	return &configuredModelHandler{
		configuredModelService: spec.ConfiguredModelService,
		logger:                 spec.Logger,
	}
}

func (h *configuredModelHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	var request api.CreateConfiguredModelRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	model, err := h.configuredModelService.CreateForOrganisation(
		ctx,
		orgID,
		converters.CreateConfiguredModel(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentConfiguredModel(*model)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write configured model response: %v", err)
	}
}

func (h *configuredModelHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	model, err := h.configuredModelService.GetForOrganisation(
		ctx,
		params["orgId"],
		params["modelId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentConfiguredModel(*model)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write configured model response: %v", err)
	}
}

func (h *configuredModelHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	models, err := h.configuredModelService.ListForOrganisation(ctx, orgID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentConfiguredModelList(models)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write configured model list response: %v", err)
	}
}

func (h *configuredModelHandler) Retire(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	if err := h.configuredModelService.RetireForOrganisation(ctx, params["orgId"], params["modelId"]); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *configuredModelHandler) UpdatePricing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.ModelPricing
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	model, err := h.configuredModelService.UpdatePricingForOrganisation(
		ctx,
		params["orgId"],
		params["modelId"],
		converters.ConfiguredModelPricing(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentConfiguredModel(*model)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write configured model response: %v", err)
	}
}
