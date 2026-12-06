package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

type ProjectMemberHandlerSpec struct {
	ProjectMemberService services.ProjectMemberService
	Logger               logger.Logger
}

type projectMemberHandler struct {
	memberService services.ProjectMemberService
	logger        logger.Logger
}

func NewProjectMemberHandler(spec ProjectMemberHandlerSpec) *projectMemberHandler {
	return &projectMemberHandler{
		memberService: spec.ProjectMemberService,
		logger:        spec.Logger,
	}
}

func (h *projectMemberHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	members, err := h.memberService.List(ctx, mux.Vars(r)["projectId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentProjectMemberList(members)); err != nil {
		h.logger.Error(ctx, "write project member list response: %v", err)
	}
}

func (h *projectMemberHandler) Add(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.AddProjectMemberRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	membership, err := h.memberService.Add(ctx, mux.Vars(r)["projectId"], request.UserId, auth.ProjectRole(request.Role))
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusCreated, presenters.PresentProjectMember(*membership)); err != nil {
		h.logger.Error(ctx, "write project member response: %v", err)
	}
}

func (h *projectMemberHandler) ChangeRole(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.ChangeProjectMemberRoleRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	vars := mux.Vars(r)
	membership, err := h.memberService.ChangeRole(ctx, vars["projectId"], vars["userId"], auth.ProjectRole(request.Role))
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentProjectMember(*membership)); err != nil {
		h.logger.Error(ctx, "write project member response: %v", err)
	}
}

func (h *projectMemberHandler) Remove(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	if err := h.memberService.Remove(ctx, vars["projectId"], vars["userId"]); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
