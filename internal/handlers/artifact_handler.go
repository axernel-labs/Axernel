package handlers

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

type ArtifactHandlerSpec struct {
	ArtifactService services.ArtifactService
	Logger          logger.Logger
}

type artifactHandler struct {
	artifactService services.ArtifactService
	logger          logger.Logger
}

func NewArtifactHandler(spec ArtifactHandlerSpec) *artifactHandler {
	return &artifactHandler{
		artifactService: spec.ArtifactService,
		logger:          spec.Logger,
	}
}

func (h *artifactHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	artifact, err := h.artifactService.Get(ctx, params["projectId"], params["artifactId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentArtifact(*artifact)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write artifact response: %v", err)
	}
}

func (h *artifactHandler) Download(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	artifact, content, err := h.artifactService.OpenContent(ctx, params["projectId"], params["artifactId"])
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	defer func() {
		if err := content.Close(); err != nil {
			h.logger.Error(ctx, "close artifact %s content: %v", artifact.ID, err)
		}
	}()

	mediaType := artifact.MediaType
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(
		"attachment",
		map[string]string{"filename": artifact.FileName()},
	))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if artifact.Status.SizeBytes != nil {
		w.Header().Set("Content-Length", strconv.FormatInt(*artifact.Status.SizeBytes, 10))
	}
	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, content); err != nil {
		h.logger.Error(ctx, "stream artifact %s content: %v", artifact.ID, err)
	}
}
