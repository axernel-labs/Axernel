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

type OrganisationMemberHandlerSpec struct {
	OrganisationMemberService services.OrganisationMemberService
	Logger                    logger.Logger
}

type organisationMemberHandler struct {
	memberService services.OrganisationMemberService
	logger        logger.Logger
}

func NewOrganisationMemberHandler(spec OrganisationMemberHandlerSpec) *organisationMemberHandler {
	return &organisationMemberHandler{
		memberService: spec.OrganisationMemberService,
		logger:        spec.Logger,
	}
}

func (h *organisationMemberHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	members, err := h.memberService.List(ctx, mux.Vars(r)["orgId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentOrganisationMemberList(members)); err != nil {
		h.logger.Error(ctx, "write organisation member list response: %v", err)
	}
}

func (h *organisationMemberHandler) Add(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.AddOrganisationMemberRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	membership, err := h.memberService.Add(ctx, mux.Vars(r)["orgId"], request.Email, auth.OrganisationRole(request.Role))
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusCreated, presenters.PresentOrganisationMember(*membership)); err != nil {
		h.logger.Error(ctx, "write organisation member response: %v", err)
	}
}

func (h *organisationMemberHandler) ChangeRole(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.ChangeOrganisationMemberRoleRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	vars := mux.Vars(r)
	membership, err := h.memberService.ChangeRole(ctx, vars["orgId"], vars["userId"], auth.OrganisationRole(request.Role))
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentOrganisationMember(*membership)); err != nil {
		h.logger.Error(ctx, "write organisation member response: %v", err)
	}
}

func (h *organisationMemberHandler) Remove(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	if err := h.memberService.Remove(ctx, vars["orgId"], vars["userId"]); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
