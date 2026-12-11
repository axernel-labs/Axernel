package handlers

import (
	"net/http"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/google/uuid"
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

func (h *projectHandler) GetUsage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filter, err := parseProjectUsageFilter(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	projectID := mux.Vars(r)["projectId"]
	report, err := h.projectService.GetUsage(ctx, projectID, filter)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, presenters.PresentProjectUsage(*report)); err != nil {
		h.logger.Error(ctx, "write project usage response: %v", err)
	}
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

func parseProjectUsageFilter(r *http.Request) (stores.ProjectUsageFilter, error) {
	var filter stores.ProjectUsageFilter

	from, err := parseUsageDate(r, "from")
	if err != nil {
		return filter, err
	}
	to, err := parseUsageDate(r, "to")
	if err != nil {
		return filter, err
	}
	agentID, err := parseSingleQueryParameter(r, "agentId")
	if err != nil {
		return filter, err
	}

	filter.From = from
	filter.To = to
	if r.URL.Query().Has("agentId") {
		id, err := uuid.Parse(agentID)
		if err != nil {
			return filter, apperrors.InvalidRequest("agentId must be a UUID.")
		}
		filter.AgentID = id.String()
	}
	return filter, nil
}

func parseUsageDate(r *http.Request, name string) (*time.Time, error) {
	value, err := parseSingleQueryParameter(r, name)
	if err != nil {
		return nil, err
	}
	if !r.URL.Query().Has(name) {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, apperrors.InvalidRequest(name + " must be a date in YYYY-MM-DD format.")
	}
	return &date, nil
}
