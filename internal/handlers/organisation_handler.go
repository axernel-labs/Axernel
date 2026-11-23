package handlers

import (
	"net/http"

	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

type OrganisationHandlerSpec struct {
	OrganisationService services.OrganisationService
	Logger              logger.Logger
}

type organisationHandler struct {
	organisationService services.OrganisationService
	logger              logger.Logger
}

func NewOrganisationHandler(spec OrganisationHandlerSpec) *organisationHandler {
	return &organisationHandler{
		organisationService: spec.OrganisationService,
		logger:              spec.Logger,
	}
}

func (h *organisationHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	organisation, err := h.organisationService.Get(ctx, mux.Vars(r)["orgId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentOrganisation(*organisation)); err != nil {
		h.logger.Error(ctx, "write organisation response: %v", err)
	}
}

func (h *organisationHandler) ListCurrentUserOrganisations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	memberships, err := h.organisationService.ListCurrentUserOrganisations(ctx, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentCurrentUserOrganisationList(memberships)); err != nil {
		h.logger.Error(ctx, "write current user organisations response: %v", err)
	}
}
