package handlers

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
)

const uploadMemoryBytes = 8 << 20

type FileHandlerSpec struct {
	FileService     services.FileService
	MaxRequestBytes int64
	Logger          logger.Logger
}

type fileHandler struct {
	files           services.FileService
	maxRequestBytes int64
	logger          logger.Logger
}

func NewFileHandler(spec FileHandlerSpec) *fileHandler {
	return &fileHandler{
		files:           spec.FileService,
		maxRequestBytes: spec.MaxRequestBytes,
		logger:          spec.Logger,
	}
}

func (h *fileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer h.removeUploadTemporaryFiles(r)

	if err := h.parseUploadForm(w, r); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	content, header, err := r.FormFile("file")
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	defer func() { _ = content.Close() }()

	input := services.UploadFileInput{
		Name:      header.Filename,
		MediaType: uploadedFileMediaType(header),
		Content:   content,
	}

	file, err := h.uploadForOwner(r, input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusCreated, presenters.PresentFile(*file)); err != nil {
		h.logger.Error(ctx, "write uploaded file response: %v", err)
	}
}

func (h *fileHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	file, err := h.getForOwner(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, presenters.PresentFile(*file)); err != nil {
		h.logger.Error(ctx, "write file response: %v", err)
	}
}

func (h *fileHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	files, err := h.listForOwner(r, params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, presenters.PresentFileList(files)); err != nil {
		h.logger.Error(ctx, "write file list response: %v", err)
	}
}

func (h *fileHandler) Download(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	file, content, err := h.openContentForOwner(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	defer func() {
		if err := content.Close(); err != nil {
			h.logger.Error(ctx, "close file %s content: %v", file.ID, err)
		}
	}()

	w.Header().Set("Content-Type", file.MediaType)
	w.Header().Set("Content-Length", strconv.FormatInt(file.SizeBytes, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType(
		"attachment",
		map[string]string{"filename": file.Name},
	))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, content); err != nil {
		h.logger.Error(ctx, "stream file %s content: %v", file.ID, err)
	}
}

func (h *fileHandler) parseUploadForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestBytes)
	if err := r.ParseMultipartForm(uploadMemoryBytes); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return &apperrors.Error{
				Code:    apperrors.CodeFileTooLarge,
				Message: "Upload request exceeds the configured request limits.",
			}
		}
		return apperrors.InvalidRequest("Request must contain one multipart file field.")
	}

	form := r.MultipartForm
	if len(form.Value) != 0 || len(form.File) != 1 || len(form.File["file"]) != 1 {
		return apperrors.InvalidRequest("Request must contain exactly one file field.")
	}
	return nil
}

func (h *fileHandler) removeUploadTemporaryFiles(r *http.Request) {
	if r.MultipartForm == nil {
		return
	}
	if err := r.MultipartForm.RemoveAll(); err != nil {
		h.logger.Error(r.Context(), "remove temporary upload files: %v", err)
	}
}

func (h *fileHandler) uploadForOwner(r *http.Request, input services.UploadFileInput) (*models.File, error) {
	params := mux.Vars(r)
	if projectID, exists := params["projectId"]; exists {
		return h.files.UploadForProject(r.Context(), projectID, input)
	}
	return h.files.UploadForOrganisation(r.Context(), params["orgId"], input)
}

func (h *fileHandler) getForOwner(r *http.Request) (*models.File, error) {
	params := mux.Vars(r)
	if projectID, exists := params["projectId"]; exists {
		return h.files.GetForProject(r.Context(), projectID, params["fileId"])
	}
	return h.files.GetForOrganisation(r.Context(), params["orgId"], params["fileId"])
}

func (h *fileHandler) listForOwner(
	r *http.Request,
	listParams stores.ListParams,
) (*stores.PaginatedResult[models.File], error) {
	params := mux.Vars(r)
	if projectID, exists := params["projectId"]; exists {
		return h.files.ListForProject(r.Context(), projectID, listParams)
	}
	return h.files.ListForOrganisation(r.Context(), params["orgId"], listParams)
}

func (h *fileHandler) openContentForOwner(r *http.Request) (*models.File, io.ReadCloser, error) {
	params := mux.Vars(r)
	if projectID, exists := params["projectId"]; exists {
		return h.files.OpenContentForProject(r.Context(), projectID, params["fileId"])
	}
	return h.files.OpenContentForOrganisation(r.Context(), params["orgId"], params["fileId"])
}

func uploadedFileMediaType(header *multipart.FileHeader) string {
	mediaType := header.Header.Get("Content-Type")
	if mediaType == "" {
		return "application/octet-stream"
	}
	return mediaType
}
