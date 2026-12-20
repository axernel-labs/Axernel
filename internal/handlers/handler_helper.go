package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/sdk/go/api"
	"github.com/google/uuid"
)

func decodeRequest(r *http.Request, destination any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return apperrors.InvalidRequest("Unable to read request body.")
	}

	if err := json.Unmarshal(body, destination); err != nil {
		return apperrors.InvalidRequest("Invalid JSON request body.")
	}
	return nil
}

func decodeOptionalRequest(r *http.Request, destination any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return apperrors.InvalidRequest("Unable to read request body.")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return apperrors.InvalidRequest("Invalid JSON request body.")
	}
	return nil
}

func parseSingleQueryParameter(r *http.Request, name string) (string, error) {
	values := r.URL.Query()[name]
	if len(values) > 1 {
		return "", apperrors.InvalidRequest(
			"Query parameter " + name + " must be provided only once.",
		)
	}
	if len(values) == 0 {
		return "", nil
	}
	return values[0], nil
}

func parseUUIDParameter(r *http.Request, name string) (string, error) {
	value, err := parseSingleQueryParameter(r, name)
	if err != nil || value == "" {
		return "", err
	}

	id, err := uuid.Parse(value)
	if err != nil {
		return "", apperrors.InvalidRequest(name + " must be a UUID.")
	}
	return id.String(), nil
}

func parseListParams(r *http.Request) (stores.ListParams, error) {
	page, err := parseIntegerParameter(r, "page", 1)
	if err != nil {
		return stores.ListParams{}, err
	}

	pageSize, err := parseIntegerParameter(r, "page_size", stores.DefaultPageSize)
	if err != nil {
		return stores.ListParams{}, err
	}

	return stores.ListParams{
		Page:     page,
		PageSize: pageSize,
	}.Normalize(), nil
}

func parseIntegerParameter(r *http.Request, name string, defaultValue int) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return defaultValue, nil
	}

	number, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, apperrors.InvalidRequest("Query parameter " + name + " must be a 32-bit integer.")
	}
	return int(number), nil
}

func writeJSON(w http.ResponseWriter, status int, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(body)
	return err
}

func WriteError(ctx context.Context, w http.ResponseWriter, log logger.Logger, err error) {
	response := api.APIError{
		Code:    string(apperrors.CodeInternal),
		Message: "An internal error occurred.",
	}
	status := http.StatusInternalServerError

	var applicationError *apperrors.Error
	if errors.As(err, &applicationError) {
		status = errorStatusCode(applicationError.Code)
		if status != http.StatusInternalServerError {
			response.Code = string(applicationError.Code)
			response.Message = applicationError.Message
		}
	}

	switch {
	case response.Code == string(apperrors.CodeStreamNotReady):
		log.Debug(ctx, "request came before the run stream was ready: %v", err)
	case status >= http.StatusInternalServerError:
		log.Error(ctx, "request failed: %v", err)
	}

	if err := writeJSON(w, status, response); err != nil {
		log.Error(ctx, "write error response: %v", err)
	}
}

func errorStatusCode(code apperrors.Code) int {
	switch code {
	case apperrors.CodeFileTooLarge, apperrors.CodeRequestTooLarge:
		return http.StatusRequestEntityTooLarge
	case apperrors.CodeUnauthenticated, apperrors.CodeOAuthStateInvalid, apperrors.CodeOAuthStateExpired:
		return http.StatusUnauthorized
	case apperrors.CodeForbidden, apperrors.CodeSignupDisabled, apperrors.CodeOAuthEmailUnverified:
		return http.StatusForbidden
	case apperrors.CodeInvalidRequest,
		apperrors.CodeInvalidConfiguration,
		apperrors.CodeReferencedResourceMissing,
		apperrors.CodeArtifactNotReady,
		apperrors.CodeModelProviderRetired,
		apperrors.CodeConfiguredModelRetired:
		return http.StatusBadRequest
	case apperrors.CodeNotFound:
		return http.StatusNotFound
	case apperrors.CodeAlreadyExists,
		apperrors.CodeConflict,
		apperrors.CodeAccountExists,
		apperrors.CodeLastOrganisationAdmin,
		apperrors.CodeMCPAuthorizationDeleting,
		apperrors.CodeMCPAuthorizationInUse,
		apperrors.CodeMCPAuthorizationAlreadyConnected,
		apperrors.CodeMCPAuthorizationChanged,
		apperrors.CodeMCPOAuthConsentAlreadyGranted,
		apperrors.CodeComputeProviderInUse,
		apperrors.CodeModelProviderInUse,
		apperrors.CodeConfiguredModelInUse,
		apperrors.CodeInputRequired,
		apperrors.CodeInputRequestSuperseded,
		apperrors.CodeSessionClosed,
		apperrors.CodeSessionHasUnfinishedRun,
		apperrors.CodeSecretInUse:
		return http.StatusConflict
	case apperrors.CodeOAuthProviderFailed,
		apperrors.CodeMCPDiscoveryFailed,
		apperrors.CodeComputeProviderUnavailable:
		return http.StatusBadGateway
	case apperrors.CodeStreamSourceLost:
		return http.StatusGone
	case apperrors.CodeStreamNotReady,
		apperrors.CodeStreamUnavailable,
		apperrors.CodeDatabaseUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
