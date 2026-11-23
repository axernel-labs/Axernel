package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

type ProjectHandlerSpec struct {
	ProjectService services.ProjectService
	Logger         logger.Logger
}

type projectHandler struct {
	projectService services.ProjectService
	logger         logger.Logger
}

func NewProjectHandler(spec ProjectHandlerSpec) *projectHandler {
	return &projectHandler{
		projectService: spec.ProjectService,
		logger:         spec.Logger,
	}
}

func (h *projectHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.CreateProjectRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	project, err := h.projectService.Create(ctx, mux.Vars(r)["orgId"], request.Name)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.writeProject(w, r, http.StatusCreated, project)
}

func (h *projectHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	projects, err := h.projectService.List(ctx, mux.Vars(r)["orgId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentProjectList(projects)); err != nil {
		h.logger.Error(ctx, "write project list response: %v", err)
	}
}

func (h *projectHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	project, err := h.projectService.Get(ctx, mux.Vars(r)["projectId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.writeProject(w, r, http.StatusOK, project)
}

func (h *projectHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.UpdateProjectRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	project, err := h.projectService.Rename(ctx, mux.Vars(r)["projectId"], request.Name)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.writeProject(w, r, http.StatusOK, project)
}

func (h *projectHandler) writeProject(w http.ResponseWriter, r *http.Request, status int, project *models.Project) {
	if err := writeJSON(w, status, presenters.PresentProject(*project)); err != nil {
		h.logger.Error(r.Context(), "write project response: %v", err)
	}
}
