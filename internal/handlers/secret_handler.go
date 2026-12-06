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

type SecretHandlerSpec struct {
	SecretService services.SecretService
	Logger        logger.Logger
}

type secretHandler struct {
	secretService services.SecretService
	logger        logger.Logger
}

func NewSecretHandler(spec SecretHandlerSpec) *secretHandler {
	return &secretHandler{
		secretService: spec.SecretService,
		logger:        spec.Logger,
	}
}

func (h *secretHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	var request api.CreateSecretRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertCreateSecretRequest(request)
	secret, err := h.secretService.CreateForProject(ctx, projectID, input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSecret(*secret)
	if err := writeJSON(w, http.StatusCreated, response); err != nil {
		h.logger.Error(ctx, "write secret response: %v", err)
	}
}

func (h *secretHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := mux.Vars(r)["projectId"]

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	secrets, err := h.secretService.ListForProject(ctx, projectID, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSecretList(secrets)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write secret list response: %v", err)
	}
}

func (h *secretHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	secret, err := h.secretService.GetForProject(ctx, vars["projectId"], vars["secretId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSecret(*secret)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write secret response: %v", err)
	}
}

func (h *secretHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	var request api.UpdateSecretRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertUpdateSecretRequest(request)
	secret, err := h.secretService.UpdateForProject(ctx, vars["projectId"], vars["secretId"], input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSecret(*secret)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write secret response: %v", err)
	}
}

func (h *secretHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	if err := h.secretService.DeleteForProject(ctx, vars["projectId"], vars["secretId"]); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *secretHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	versions, err := h.secretService.ListVersionsForProject(ctx, vars["projectId"], vars["secretId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSecretVersionList(versions)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write secret version list response: %v", err)
	}
}

func (h *secretHandler) GetVersion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	version, err := h.secretService.GetVersionForProject(
		ctx, vars["projectId"], vars["secretId"], vars["versionId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentSecretVersion(*version)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write secret version response: %v", err)
	}
}
