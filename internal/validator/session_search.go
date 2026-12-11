package validator

import (
	"strings"
	"unicode/utf8"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
)

func ParseSessionSearch(value string) (string, error) {
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return "", apperrors.InvalidRequest("Session search must be valid text.")
	}
	return strings.TrimSpace(value), nil
}
