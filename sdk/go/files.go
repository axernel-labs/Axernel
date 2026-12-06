package sdk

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

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
)

type FileUpload struct {
	Name      string
	MediaType string
	Content   io.Reader
}

func (c *Client) Upload(
	ctx context.Context,
	orgID string,
	projectID *string,
	input FileUpload,
) (*api.File, error) {
	body, contentType, err := multipartUploadBody(input)
	if err != nil {
		return nil, err
	}

	request, err := c.newFileRequest(
		ctx,
		http.MethodPost,
		fileCollectionPath(orgID, projectID),
		body,
	)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Accept", "application/json")

	response, err := c.API.GetConfig().HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusCreated {
		return nil, decodeFileResponseError(response)
	}

	var file api.File
	if err := json.NewDecoder(response.Body).Decode(&file); err != nil {
		return nil, fmt.Errorf("decode uploaded file: %w", err)
	}

	return &file, nil
}

func (c *Client) Download(
	ctx context.Context,
	orgID string,
	projectID *string,
	fileID string,
) (io.ReadCloser, error) {
	endpoint := fileCollectionPath(orgID, projectID) +
		"/" + url.PathEscape(fileID) + "/content"

	request, err := c.newFileRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	response, err := c.API.GetConfig().HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		defer func() { _ = response.Body.Close() }()
		return nil, decodeFileResponseError(response)
	}

	return response.Body, nil
}

func (c *Client) newFileRequest(
	ctx context.Context,
	method string,
	endpoint string,
	body io.Reader,
) (*http.Request, error) {
	configuration := c.API.GetConfig()
	address := strings.TrimRight(configuration.Servers[0].URL, "/") + endpoint
	request, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, err
	}

	for name, value := range configuration.DefaultHeader {
		request.Header.Set(name, value)
	}
	return request, nil
}

func fileCollectionPath(orgID string, projectID *string) string {
	if projectID != nil {
		return "/api/v1/projects/" + url.PathEscape(*projectID) + "/files"
	}

	return "/api/v1/organisations/" + url.PathEscape(orgID) + "/files"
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

func decodeFileResponseError(response *http.Response) error {
	var failure api.APIError
	if err := json.NewDecoder(response.Body).Decode(&failure); err != nil {
		return fmt.Errorf("decode HTTP %d file error: %w", response.StatusCode, err)
	}

	return &Error{StatusCode: response.StatusCode, Response: failure}
}
