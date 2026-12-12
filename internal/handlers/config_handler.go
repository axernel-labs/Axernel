package handlers

import (
	"net/http"

	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

type ConfigHandlerSpec struct {
	GitHubSignInEnabled bool
	SignupEnabled       bool
	Logger              logger.Logger
}

type configHandler struct {
	appConfig api.AppConfig
	logger    logger.Logger
}

func NewConfigHandler(spec ConfigHandlerSpec) *configHandler {
	return &configHandler{
		appConfig: api.AppConfig{
			GithubSignInEnabled: spec.GitHubSignInEnabled,
			SignupEnabled:       spec.SignupEnabled,
		},
		logger: spec.Logger,
	}
}

func (h *configHandler) Get(w http.ResponseWriter, r *http.Request) {
	if err := writeJSON(w, http.StatusOK, h.appConfig); err != nil {
		h.logger.Error(r.Context(), "write app config response: %v", err)
	}
}
