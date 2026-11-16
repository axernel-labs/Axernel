package file

import (
	"mime"
	"strings"
	"unicode"
	"unicode/utf8"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

func ValidateName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return apperrors.InvalidRequest("File name is required.")
	case !utf8.ValidString(name):
		return apperrors.InvalidRequest("File name must contain valid UTF-8.")
	case name == "." || name == "..":
		return apperrors.InvalidRequest("File name must not be a directory reference.")
	case strings.ContainsAny(name, `/\`):
		return apperrors.InvalidRequest("File name must not contain path separators.")
	case strings.ContainsFunc(name, unicode.IsControl):
		return apperrors.InvalidRequest("File name must not contain control characters.")
	default:
		return nil
	}
}

func ValidateMediaType(mediaType string) error {
	parsed, _, err := mime.ParseMediaType(mediaType)
	if err != nil || !strings.Contains(parsed, "/") {
		return apperrors.InvalidRequest("File media type is invalid.")
	}
	return nil
}
