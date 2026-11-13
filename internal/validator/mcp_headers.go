package validator

import (
	"fmt"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"golang.org/x/net/http/httpguts"
)

func ValidateMCPHeaders(
	requiredHeaders []string,
	headers map[string]string,
) error {
	valuesByName := make(map[string]string, len(headers))

	for name, value := range headers {
		if !httpguts.ValidHeaderFieldName(name) {
			return apperrors.InvalidRequest(
				fmt.Sprintf("MCP header name %q is invalid.", name),
			)
		}

		normalizedName := strings.ToLower(name)
		if _, exists := valuesByName[normalizedName]; exists {
			return apperrors.InvalidRequest(
				fmt.Sprintf("MCP header name %q is duplicated.", name),
			)
		}

		if !httpguts.ValidHeaderFieldValue(value) {
			return apperrors.InvalidRequest(
				fmt.Sprintf("MCP header %q has an invalid value.", name),
			)
		}

		valuesByName[normalizedName] = value
	}

	for _, name := range requiredHeaders {
		value := valuesByName[strings.ToLower(name)]
		if strings.TrimSpace(value) == "" {
			return apperrors.InvalidRequest(
				fmt.Sprintf("MCP header %q is required.", name),
			)
		}
	}

	return nil
}
