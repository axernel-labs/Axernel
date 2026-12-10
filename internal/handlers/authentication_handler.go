package handlers

import (
	"errors"
	"net/http"
	"net/url"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/converters"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

const (
	signInPagePath        = "/login"
	authErrorOAuthDenied  = "oauth_denied"
	authErrorSignInFailed = "sign_in_failed"
)

type AuthenticationHandlerSpec struct {
	AuthenticationService services.AuthenticationService
	SecureCookies         bool
	Logger                logger.Logger
}

type authenticationHandler struct {
	authenticationService services.AuthenticationService
	sessionCookies        sessionCookies
	signInAttemptCookie   signInAttemptCookie
	logger                logger.Logger
}

func NewAuthenticationHandler(spec AuthenticationHandlerSpec) *authenticationHandler {
	return &authenticationHandler{
		authenticationService: spec.AuthenticationService,
		sessionCookies:        sessionCookies{secure: spec.SecureCookies},
		signInAttemptCookie:   signInAttemptCookie{secure: spec.SecureCookies},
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
	refreshToken, err := optionalRefreshTokenFromRequest(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if refreshToken != "" {
		if err := h.authenticationService.Logout(ctx, refreshToken); err != nil {
			WriteError(ctx, w, h.logger, err)
			return
		}
	}
	h.sessionCookies.clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *authenticationHandler) StartGitHubSignIn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start, err := h.authenticationService.StartGitHubSignIn(ctx, r.URL.Query().Get("return_to"))
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	h.signInAttemptCookie.set(w, start.SignedAttempt, start.AttemptExpiresAt)
	http.Redirect(w, r, start.AuthorizationURL, http.StatusFound)
}

func (h *authenticationHandler) CompleteGitHubSignIn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()
	signedAttempt := h.signInAttemptCookie.read(r)
	h.signInAttemptCookie.clear(w)

	if query.Get("error") != "" {
		h.redirectToSignIn(w, r, authErrorOAuthDenied)
		return
	}

	result, err := h.authenticationService.CompleteGitHubSignIn(ctx, services.CompleteOAuthSignInInput{
		Code:          query.Get("code"),
		State:         query.Get("state"),
		SignedAttempt: signedAttempt,
	})
	if err != nil {
		h.logger.Warn(ctx, "GitHub sign-in failed: %v", err)
		h.redirectToSignIn(w, r, signInErrorCode(err))
		return
	}
	h.sessionCookies.set(w, result.SignedInUser)
	http.Redirect(w, r, result.ReturnTo, http.StatusFound)
}

func (h *authenticationHandler) redirectToSignIn(w http.ResponseWriter, r *http.Request, authError string) {
	http.Redirect(w, r, signInPagePath+"?auth_error="+url.QueryEscape(authError), http.StatusFound)
}

func signInErrorCode(err error) string {
	var applicationError *apperrors.Error
	if !errors.As(err, &applicationError) {
		return authErrorSignInFailed
	}
	switch applicationError.Code {
	case apperrors.CodeOAuthStateInvalid,
		apperrors.CodeOAuthStateExpired,
		apperrors.CodeOAuthProviderFailed,
		apperrors.CodeOAuthEmailUnverified,
		apperrors.CodeAccountExists,
		apperrors.CodeSignupDisabled:
		return string(applicationError.Code)
	default:
		return authErrorSignInFailed
	}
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
	refreshToken, err := optionalRefreshTokenFromRequest(r)
	if err != nil {
		return "", err
	}
	if refreshToken == "" {
		return "", apperrors.InvalidRequest("Refresh token is required.")
	}
	return refreshToken, nil
}

func optionalRefreshTokenFromRequest(r *http.Request) (string, error) {
	if cookie, err := r.Cookie(RefreshTokenCookieName); err == nil && cookie.Value != "" {
		return cookie.Value, nil
	}
	var request api.RefreshTokenRequest
	if err := decodeOptionalRequest(r, &request); err != nil {
		return "", err
	}
	return request.GetRefreshToken(), nil
}
