package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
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
