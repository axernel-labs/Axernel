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

type SessionHandlerSpec struct {
	SessionService services.SessionService
	Logger         logger.Logger
}

type sessionHandler struct {
	sessionService services.SessionService
	logger         logger.Logger
}

func NewSessionHandler(spec SessionHandlerSpec) *sessionHandler {
	return &sessionHandler{
		sessionService: spec.SessionService,
		logger:         spec.Logger,
	}
}

func (h *sessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	var request api.CreateSessionRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertCreateSessionRequest(request)
	session, err := h.sessionService.Create(ctx, projectID, input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSession(*session)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write session response: %v", err)
	}
}

func (h *sessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	session, err := h.sessionService.Get(
		ctx,
		params["projectId"],
		params["sessionId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSession(*session)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write session response: %v", err)
	}
}

func (h *sessionHandler) GetUsage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	usage, err := h.sessionService.GetUsage(ctx, params["projectId"], params["sessionId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSessionUsage(*usage)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write session usage response: %v", err)
	}
}

func (h *sessionHandler) Close(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	session, err := h.sessionService.Close(
		ctx,
		params["projectId"],
		params["sessionId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSession(*session)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write session response: %v", err)
	}
}

func (h *sessionHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	metadataSelector, err := parseSingleQueryParameter(r, "metadataSelector")
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	stateSelector, err := parseSingleQueryParameter(r, "state")
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	agentID, err := parseUUIDParameter(r, "agentId")
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	search, err := parseSingleQueryParameter(r, "search")
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	sort, err := parseSingleQueryParameter(r, "sort")
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	sessions, err := h.sessionService.List(ctx, projectID, services.ListSessionsInput{
		MetadataSelector: metadataSelector,
		StateSelector:    stateSelector,
		AgentID:          agentID,
		Search:           search,
		Sort:             sort,
	}, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSessionList(sessions)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write session list response: %v", err)
	}
}
