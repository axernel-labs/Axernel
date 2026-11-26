package environment

import (
	"fmt"
	"regexp"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

const reservedVariablePrefix = "AXERNEL_"

var variableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type environmentValidator struct{}

func NewEnvironmentValidator() validator.EnvironmentValidator {
	return environmentValidator{}
}

func (environmentValidator) Validate(name string, spec models.EnvironmentSpec) error {
	switch {
	case strings.TrimSpace(name) == "":
		return apperrors.InvalidRequest("Environment name is required.")
	case strings.TrimSpace(spec.Image) == "":
		return apperrors.InvalidRequest("Environment image is required.")
	case spec.Resources.CPU <= 0:
		return apperrors.InvalidRequest("Environment CPU must be greater than zero.")
	case spec.Resources.MemoryMiB <= 0:
		return apperrors.InvalidRequest("Environment memory must be greater than zero.")
	}

	for variableName := range spec.Variables {
		if err := validateVariableName(variableName); err != nil {
			return err
		}
	}

	for _, tool := range spec.Tools {
		if strings.TrimSpace(tool.Name) == "" || strings.TrimSpace(tool.Description) == "" {
			return apperrors.InvalidRequest("Environment tools need a name and a description.")
		}
	}

	return nil
}

func validateVariableName(name string) error {
	switch {
	case !variableNamePattern.MatchString(name):
		return apperrors.InvalidRequest(fmt.Sprintf(
			"Environment variable %q must start with a letter or underscore and contain only letters, digits and underscores.",
			name,
		))
	case strings.HasPrefix(strings.ToUpper(name), reservedVariablePrefix):
		return apperrors.InvalidRequest(fmt.Sprintf(
			"Environment variable %q uses the reserved prefix %s.", name, reservedVariablePrefix,
		))
	default:
		return nil
	}
}
