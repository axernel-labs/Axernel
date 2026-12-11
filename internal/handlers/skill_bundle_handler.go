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

type SkillBundleHandlerSpec struct {
	SkillBundleService services.SkillBundleService
	Logger             logger.Logger
}

type skillBundleHandler struct {
	skillBundleService services.SkillBundleService
	logger             logger.Logger
}

func NewSkillBundleHandler(spec SkillBundleHandlerSpec) *skillBundleHandler {
	return &skillBundleHandler{
		skillBundleService: spec.SkillBundleService,
		logger:             spec.Logger,
	}
}

func (h *skillBundleHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	var request api.CreateSkillBundleRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	bundle, err := h.skillBundleService.Create(
		ctx,
		orgID,
		converters.ConvertCreateSkillBundleRequest(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentSkillBundle(*bundle)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write skill bundle response: %v", err)
	}
}

func (h *skillBundleHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	bundle, err := h.skillBundleService.Get(
		ctx,
		params["orgId"],
		params["bundleId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentSkillBundle(*bundle)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write skill bundle response: %v", err)
	}
}

func (h *skillBundleHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	bundles, err := h.skillBundleService.List(ctx, orgID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentSkillBundleList(bundles)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write skill bundle list response: %v", err)
	}
}

func (h *skillBundleHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	versions, err := h.skillBundleService.ListVersions(ctx, vars["orgId"], vars["bundleId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, presenters.PresentSkillBundleVersionList(versions)); err != nil {
		h.logger.Error(ctx, "write skill bundle version list response: %v", err)
	}
}

func (h *skillBundleHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.UpdateSkillBundleRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	bundle, err := h.skillBundleService.Update(
		ctx,
		params["orgId"],
		params["bundleId"],
		converters.ConvertUpdateSkillBundleRequest(request),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentSkillBundle(*bundle)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write skill bundle response: %v", err)
	}
}
