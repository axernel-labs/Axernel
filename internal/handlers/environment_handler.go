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

type EnvironmentHandlerSpec struct {
	EnvironmentService services.EnvironmentService
	Logger             logger.Logger
}

type environmentHandler struct {
	environmentService services.EnvironmentService
	logger             logger.Logger
}

func NewEnvironmentHandler(spec EnvironmentHandlerSpec) *environmentHandler {
	return &environmentHandler{
		environmentService: spec.EnvironmentService,
		logger:             spec.Logger,
	}
}

func (h *environmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	var request api.CreateEnvironmentRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertCreateEnvironmentRequest(request)
	environment, err := h.environmentService.CreateForProject(ctx, projectID, input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentEnvironment(*environment)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write environment response: %v", err)
	}
}

func (h *environmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.UpdateEnvironmentRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertUpdateEnvironmentRequest(request)
	environment, err := h.environmentService.UpdateForProject(
		ctx, params["projectId"], params["environmentId"], input,
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentEnvironment(*environment)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write environment response: %v", err)
	}
}

func (h *environmentHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	environments, err := h.environmentService.List(ctx, projectID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentEnvironmentList(environments)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write environment list response: %v", err)
	}
}

func (h *environmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	environment, err := h.environmentService.Get(ctx, params["projectId"], params["environmentId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentEnvironment(*environment)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write environment response: %v", err)
	}
}

func (h *environmentHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	versions, err := h.environmentService.ListVersions(ctx, vars["projectId"], vars["environmentId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentEnvironmentVersionList(versions)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write environment version list response: %v", err)
	}
}

func (h *environmentHandler) GetVersion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	version, err := h.environmentService.GetVersion(
		ctx, vars["projectId"], vars["environmentId"], vars["versionId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentEnvironmentVersion(*version)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write environment version response: %v", err)
	}
}
