package handlers

import (
	"net/http"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

const (
	AccessTokenCookieName  = "axernel_access_token"
	RefreshTokenCookieName = "axernel_refresh_token"
	refreshTokenCookiePath = "/api/v1/auth"
)

type AuthenticationHandlerSpec struct {
	AuthenticationService services.AuthenticationService
	SecureCookies         bool
	Logger                logger.Logger
}

type authenticationHandler struct {
	authenticationService services.AuthenticationService
	secureCookies         bool
	logger                logger.Logger
}

func NewAuthenticationHandler(spec AuthenticationHandlerSpec) *authenticationHandler {
	return &authenticationHandler{
		authenticationService: spec.AuthenticationService,
		secureCookies:         spec.SecureCookies,
		logger:                spec.Logger,
	}
}

func (h *authenticationHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request api.LoginRequest
	if err := decodeRequest(r, &request); err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	signedIn, err := h.authenticationService.Login(ctx, request.Email, request.Password)
	if err != nil {
		writeError(ctx, w, h.logger, err)
		return
	}

	h.setCookie(w, AccessTokenCookieName, signedIn.AccessToken, "/", signedIn.AccessTokenExpiresAt)
	h.setCookie(w, RefreshTokenCookieName, signedIn.RefreshToken, refreshTokenCookiePath, signedIn.RefreshTokenExpiresAt)

	response := presenters.PresentSignedInUser(*signedIn)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write login response: %v", err)
	}
}

func (h *authenticationHandler) setCookie(w http.ResponseWriter, name, value, path string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteStrictMode,
	})
}
