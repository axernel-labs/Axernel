package validator

import (
	"fmt"
	"regexp"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

const (
	maxSessionMetadataEntries    = 32
	maxSessionMetadataKeyBytes   = 128
	maxSessionMetadataValueBytes = 1024
)

var (
	sessionMetadataKeyCharacters   = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	sessionMetadataValueCharacters = regexp.MustCompile(`^[a-zA-Z0-9_. -]*$`)
)

func ValidateSessionMetadata(metadata map[string]string) error {
	if len(metadata) > maxSessionMetadataEntries {
		return apperrors.InvalidRequest("Session metadata can contain at most 32 entries.")
	}

	for key, value := range metadata {
		if key == "" {
			return apperrors.InvalidRequest("Session metadata keys must not be empty.")
		}
		if len(key) > maxSessionMetadataKeyBytes {
			return apperrors.InvalidRequest("Session metadata keys must not exceed 128 bytes.")
		}
		if len(value) > maxSessionMetadataValueBytes {
			return apperrors.InvalidRequest("Session metadata values must not exceed 1024 bytes.")
		}
		if !sessionMetadataKeyCharacters.MatchString(key) {
			return apperrors.InvalidRequest(
				"Session metadata keys may contain only ASCII letters, digits, underscores, hyphens, and dots.",
			)
		}
		if !sessionMetadataValueCharacters.MatchString(value) {
			return apperrors.InvalidRequest(
				"Session metadata values may contain only ASCII letters, digits, spaces, underscores, hyphens, and dots.",
			)
		}
	}
	return nil
}

func ParseSessionMetadataSelector(selector string) (map[string]string, error) {
	metadata := make(map[string]string)
	if selector == "" {
		return metadata, nil
	}

	for _, requirement := range strings.Split(selector, ",") {
		if requirement == "" {
			return nil, apperrors.InvalidRequest("Metadata selector must not contain empty requirements.")
		}

		key, value, found := strings.Cut(requirement, "=")
		if !found || strings.Contains(value, "=") {
			return nil, apperrors.InvalidRequest(
				"Each metadata selector requirement must contain exactly one '='.",
			)
		}
		if _, exists := metadata[key]; exists {
			return nil, apperrors.InvalidRequest(
				fmt.Sprintf("Metadata selector key %q is repeated.", key),
			)
		}
		metadata[key] = value
	}

	if err := ValidateSessionMetadata(metadata); err != nil {
		return nil, err
	}
	return metadata, nil
}
