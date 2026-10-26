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
		writeError(ctx, w, h.logger, err)
		return
	}

	input, err := converters.ConvertCreateAgentRequest(request)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	agent, err := h.agentService.CreateForProject(ctx, projectID, input)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgent(*agent)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write agent response: %v", err)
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
		writeError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentAgent(*agent)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write agent response: %v", err)
	}
}
