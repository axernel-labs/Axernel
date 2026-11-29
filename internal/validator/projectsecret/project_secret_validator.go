package projectsecret

import (
	"fmt"
	"regexp"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

type projectSecretValidator struct{}

func NewProjectSecretValidator() validator.ProjectSecretValidator {
	return projectSecretValidator{}
}

func (projectSecretValidator) ValidateCreate(name string, data models.SecretData) error {
	if err := validateName(name); err != nil {
		return err
	}
	return validateData(data)
}

func (projectSecretValidator) ValidateUpdate(name string, data models.SecretData) error {
	if err := validateName(name); err != nil {
		return err
	}
	if data == nil {
		return nil
	}
	return validateData(data)
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return apperrors.InvalidRequest("Secret name is required.")
	}
	return nil
}

func validateData(data models.SecretData) error {
	if len(data) == 0 {
		return apperrors.InvalidRequest("Secret data needs at least one key.")
	}

	for key, value := range data {
		switch {
		case !keyPattern.MatchString(key):
			return apperrors.InvalidRequest(fmt.Sprintf(
				"Secret key %q must have 1 to 128 letters, digits, '_', '-' or '.'.", key,
			))
		case value == "":
			return apperrors.InvalidRequest(fmt.Sprintf("Secret key %q needs a value.", key))
		}
	}
	return nil
}
