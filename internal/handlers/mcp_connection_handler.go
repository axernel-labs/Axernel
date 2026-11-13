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

type MCPConnectionHandlerSpec struct {
	MCPConnectionService services.MCPConnectionService
	Logger               logger.Logger
}

type mcpConnectionHandler struct {
	mcpConnectionService services.MCPConnectionService
	logger               logger.Logger
}

func NewMCPConnectionHandler(spec MCPConnectionHandlerSpec) *mcpConnectionHandler {
	return &mcpConnectionHandler{
		mcpConnectionService: spec.MCPConnectionService,
		logger:               spec.Logger,
	}
}

func (h *mcpConnectionHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	var request api.CreateMCPConnectionRequest
	if err := decodeRequest(r, &request); err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	connection, err := h.mcpConnectionService.Create(
		ctx,
		orgID,
		converters.ConvertCreateMCPConnectionRequest(request),
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPConnection(*connection)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write MCP connection response: %v", err)
	}
}

func (h *mcpConnectionHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	connection, err := h.mcpConnectionService.Get(
		ctx,
		params["orgId"],
		params["connectionId"],
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPConnection(*connection)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP connection response: %v", err)
	}
}

func (h *mcpConnectionHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID := mux.Vars(r)["orgId"]

	params, err := parseListParams(r)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	connections, err := h.mcpConnectionService.List(ctx, orgID, params)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentMCPConnectionList(connections)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP connection list response: %v", err)
	}
}

func (h *mcpConnectionHandler) DiscoverTools(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.DiscoverMCPToolsRequest
	if err := decodeRequest(r, &request); err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	tools, err := h.mcpConnectionService.DiscoverTools(
		ctx,
		params["projectId"],
		params["connectionId"],
		converters.ConvertDiscoverMCPToolsRequest(request),
	)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	response, err := presenters.PresentMCPToolList(tools)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write MCP tool discovery response: %v", err)
	}
}
