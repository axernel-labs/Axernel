package axernel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type FileUpload struct {
	Name string
	// MediaType is application/octet-stream when empty.
	MediaType string
	Content   io.Reader
}

type File struct {
	ID        string
	Name      string
	MediaType string
	SizeBytes int64
	SHA256    string
	CreatedAt time.Time
}

// Attachment gives an uploaded file to the agent.
type Attachment struct {
	FileID string
	// Description tells the agent what the file is for.
	Description string
}

type Files struct {
	api  *api.APIClient
	path func(context.Context) (string, error)
}

func (f *Files) Upload(ctx context.Context, upload FileUpload) (*File, error) {
	path, err := f.path(ctx)
	if err != nil {
		return nil, err
	}
	body, contentType, err := multipartUploadBody(upload)
	if err != nil {
		return nil, err
	}
	request, err := newRequest(ctx, f.api, http.MethodPost, path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", contentType)

	response, err := send(f.api, request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	var file api.File
	if err := json.NewDecoder(response.Body).Decode(&file); err != nil {
		return nil, fmt.Errorf("decode uploaded file: %w", err)
	}
	return newFile(&file), nil
}

// Download returns the file's content. The caller must close it.
func (f *Files) Download(ctx context.Context, fileID string) (io.ReadCloser, error) {
	path, err := f.path(ctx)
	if err != nil {
		return nil, err
	}
	return download(ctx, f.api, path+"/"+url.PathEscape(fileID)+"/content")
}

func newFile(file *api.File) *File {
	return &File{
		ID:        file.Id,
		Name:      file.Name,
		MediaType: file.MediaType,
		SizeBytes: file.SizeBytes,
		SHA256:    file.Sha256,
		CreatedAt: file.CreatedAt,
	}
}

func attachmentInputs(attachments []Attachment) []api.AttachmentInput {
	inputs := make([]api.AttachmentInput, 0, len(attachments))
	for _, attachment := range attachments {
		inputs = append(inputs, api.AttachmentInput{
			FileId:      attachment.FileID,
			Description: optional(attachment.Description),
		})
	}
	return inputs
}

func multipartUploadBody(input FileUpload) (io.Reader, string, error) {
	if err := validateFileUpload(input); err != nil {
		return nil, "", err
	}

	prefix, suffix, contentType, err := multipartFileEnvelope(input.Name, input.MediaType)
	if err != nil {
		return nil, "", err
	}

	body := io.MultiReader(
		bytes.NewReader(prefix),
		input.Content,
		bytes.NewReader(suffix),
	)

	return body, contentType, nil
}

func multipartFileEnvelope(name string, mediaType string) ([]byte, []byte, string, error) {
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}

	var envelope bytes.Buffer
	writer := multipart.NewWriter(&envelope)

	headers := make(textproto.MIMEHeader)
	headers.Set("Content-Disposition", mime.FormatMediaType(
		"form-data",
		map[string]string{"name": "file", "filename": name},
	))
	headers.Set("Content-Type", mediaType)

	if _, err := writer.CreatePart(headers); err != nil {
		return nil, nil, "", fmt.Errorf("create file upload part: %w", err)
	}

	contentOffset := envelope.Len()
	if err := writer.Close(); err != nil {
		return nil, nil, "", fmt.Errorf("finish file upload envelope: %w", err)
	}

	encoded := envelope.Bytes()
	return encoded[:contentOffset], encoded[contentOffset:], writer.FormDataContentType(), nil
}

func validateFileUpload(input FileUpload) error {
	if input.Content == nil {
		return fmt.Errorf("file content is required")
	}
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("file name is required")
	}
	if input.MediaType == "" {
		return nil
	}

	mediaType, _, err := mime.ParseMediaType(input.MediaType)
	if err != nil || !strings.Contains(mediaType, "/") || strings.ContainsAny(input.MediaType, "\r\n") {
		return fmt.Errorf("file media type is invalid")
	}
	return nil
}
