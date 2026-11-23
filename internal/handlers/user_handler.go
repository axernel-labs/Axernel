package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

type UserHandlerSpec struct {
	UserService   services.UserService
	SecureCookies bool
	Logger        logger.Logger
}

type userHandler struct {
	userService    services.UserService
	sessionCookies sessionCookies
	logger         logger.Logger
}

func NewUserHandler(spec UserHandlerSpec) *userHandler {
	return &userHandler{
		userService:    spec.UserService,
		sessionCookies: sessionCookies{secure: spec.SecureCookies},
		logger:         spec.Logger,
	}
}

func (h *userHandler) GetCurrent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, err := h.userService.GetCurrent(ctx)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := writeJSON(w, http.StatusOK, presenters.PresentUser(*user)); err != nil {
		h.logger.Error(ctx, "write current user response: %v", err)
	}
}

func (h *userHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.ChangePasswordRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	if err := h.userService.ChangePassword(ctx, request.CurrentPassword, request.NewPassword); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.sessionCookies.clear(w)
	w.WriteHeader(http.StatusNoContent)
}
