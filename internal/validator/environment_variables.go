package validator

import (
	"fmt"
	"regexp"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

const reservedVariablePrefix = "AXERNEL_"

var variableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func ValidateEnvironmentVariableName(name string) error {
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

func ValidateSessionSecrets(secrets map[string]string, environmentVariables map[string]string) error {
	for variable, value := range secrets {
		if err := ValidateEnvironmentVariableName(variable); err != nil {
			return err
		}
		if value == "" {
			return apperrors.InvalidRequest(fmt.Sprintf("Secret variable %q must not be empty.", variable))
		}
		if err := ValidateNotSetByEnvironment(variable, environmentVariables); err != nil {
			return err
		}
	}
	return nil
}

func ValidateNotSetByEnvironment(variable string, environmentVariables map[string]string) error {
	if _, exists := environmentVariables[variable]; exists {
		return apperrors.InvalidRequest(fmt.Sprintf(
			"Environment variable %q is already set by the agent's environment.", variable,
		))
	}
	return nil
}
