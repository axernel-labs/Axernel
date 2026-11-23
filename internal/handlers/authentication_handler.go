package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/converters"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

type AuthenticationHandlerSpec struct {
	AuthenticationService services.AuthenticationService
	SecureCookies         bool
	Logger                logger.Logger
}

type authenticationHandler struct {
	authenticationService services.AuthenticationService
	sessionCookies        sessionCookies
	logger                logger.Logger
}

func NewAuthenticationHandler(spec AuthenticationHandlerSpec) *authenticationHandler {
	return &authenticationHandler{
		authenticationService: spec.AuthenticationService,
		sessionCookies:        sessionCookies{secure: spec.SecureCookies},
		logger:                spec.Logger,
	}
}

func (h *authenticationHandler) Signup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request api.SignupRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	signedIn, err := h.authenticationService.Signup(ctx, converters.ConvertSignupRequest(request))
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.writeSignedInUser(w, r, http.StatusCreated, signedIn)
}

func (h *authenticationHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request api.LoginRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	signedIn, err := h.authenticationService.Login(ctx, request.Email, request.Password)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	h.writeSignedInUser(w, r, http.StatusOK, signedIn)
}

func (h *authenticationHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	refreshToken, err := refreshTokenFromRequest(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	signedIn, err := h.authenticationService.Refresh(ctx, refreshToken)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.writeSignedInUser(w, r, http.StatusOK, signedIn)
}

func (h *authenticationHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	refreshToken, err := refreshTokenFromRequest(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := h.authenticationService.Logout(ctx, refreshToken); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.sessionCookies.clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *authenticationHandler) writeSignedInUser(
	w http.ResponseWriter, r *http.Request, status int, signedIn *services.SignedInUser,
) {
	h.sessionCookies.set(w, signedIn)

	response := presenters.PresentSignedInUser(*signedIn)
	if err := writeJSON(w, status, response); err != nil {
		h.logger.Error(r.Context(), "write signed-in user response: %v", err)
	}
}

func refreshTokenFromRequest(r *http.Request) (string, error) {
	if cookie, err := r.Cookie(RefreshTokenCookieName); err == nil && cookie.Value != "" {
		return cookie.Value, nil
	}
	var request api.RefreshTokenRequest
	if err := decodeRequest(r, &request); err != nil {
		return "", err
	}
	if request.GetRefreshToken() == "" {
		return "", apperrors.InvalidRequest("Refresh token is required.")
	}
	return request.GetRefreshToken(), nil
}
