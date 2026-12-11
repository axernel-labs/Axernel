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

type ComputeProviderHandlerSpec struct {
	ComputeProviderService services.ComputeProviderService
	Logger                 logger.Logger
}

type computeProviderHandler struct {
	providerService services.ComputeProviderService
	logger          logger.Logger
}

func NewComputeProviderHandler(
	spec ComputeProviderHandlerSpec,
) *computeProviderHandler {
	return &computeProviderHandler{
		providerService: spec.ComputeProviderService,
		logger:          spec.Logger,
	}
}

func (h *computeProviderHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	var request api.CreateComputeProviderRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertCreateComputeProviderRequest(request)
	provider, err := h.providerService.CreateForOrganisation(ctx, orgID, input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentComputeProvider(*provider)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write compute provider response: %v", err)
	}
}

func (h *computeProviderHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	providers, err := h.providerService.ListForOrganisation(ctx, orgID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentComputeProviderList(providers)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write compute provider list response: %v", err)
	}
}

func (h *computeProviderHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	params := mux.Vars(r)

	provider, err := h.providerService.GetForOrganisation(
		ctx,
		params["orgId"],
		params["providerId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentComputeProvider(*provider)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write compute provider response: %v", err)
	}
}

func (h *computeProviderHandler) Rename(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.RenameComputeProviderRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	provider, err := h.providerService.RenameForOrganisation(
		ctx, params["orgId"], params["providerId"], request.Name,
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentComputeProvider(*provider)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write compute provider response: %v", err)
	}
}

func (h *computeProviderHandler) RotateCredentials(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.RotateComputeProviderCredentialsRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	provider, err := h.providerService.RotateCredentialsForOrganisation(
		ctx,
		params["orgId"],
		params["providerId"],
		converters.RotateComputeProviderCredentials(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentComputeProvider(*provider)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write compute provider response: %v", err)
	}
}
