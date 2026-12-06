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

type AgentHandlerSpec struct {
	AgentService services.AgentService
	Logger       logger.Logger
}

type agentHandler struct {
	agentService services.AgentService
	logger       logger.Logger
}

func NewAgentHandler(spec AgentHandlerSpec) *agentHandler {
	return &agentHandler{
		agentService: spec.AgentService,
		logger:       spec.Logger,
	}
}

func (h *agentHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	var request api.CreateAgentRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input, err := converters.ConvertCreateAgentRequest(request)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	agent, err := h.agentService.CreateForProject(ctx, projectID, input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgent(*agent)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write agent response: %v", err)
	}
}

func (h *agentHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.UpdateAgentRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input, err := converters.ConvertUpdateAgentRequest(request)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	agent, err := h.agentService.UpdateForProject(ctx, params["projectId"], params["agentId"], input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgent(*agent)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write agent response: %v", err)
	}
}

func (h *agentHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	agents, err := h.agentService.ListForProject(ctx, projectID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgentList(agents)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write agent list response: %v", err)
	}
}

func (h *agentHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	agent, err := h.agentService.GetForProject(
		ctx,
		params["projectId"],
		params["agentId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgent(*agent)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write agent response: %v", err)
	}
}

func (h *agentHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	versions, err := h.agentService.ListVersions(ctx, vars["projectId"], vars["agentId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgentVersionList(versions)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write agent version list response: %v", err)
	}
}

func (h *agentHandler) GetVersion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	version, err := h.agentService.GetVersion(ctx, vars["projectId"], vars["agentId"], vars["versionId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgentVersion(*version)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write agent version response: %v", err)
	}
}
