package computeprovider

import (
	"slices"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func ValidateCredentials(
	providerType models.ComputeProviderType,
	credentials models.SecretData,
) error {
	switch providerType {
	case models.ComputeProviderDocker:
		if len(credentials) != 0 {
			return apperrors.InvalidRequest("Local Docker providers do not accept credentials.")
		}
		return nil

	case models.ComputeProviderModal:
		return validateCredentialKeys(
			credentials,
			models.ModalCredentialTokenID,
			models.ModalCredentialTokenSecret,
		)

	case models.ComputeProviderOpenSandbox:
		return validateCredentialKeys(credentials, models.OpenSandboxCredentialAPIKey)

	default:
		return apperrors.InvalidRequest("Compute provider type is unsupported.")
	}
}

func validateCredentialKeys(credentials models.SecretData, requiredKeys ...string) error {
	for _, key := range requiredKeys {
		value, exists := credentials[key]
		if !exists || strings.TrimSpace(value) == "" {
			return apperrors.InvalidRequest("Credential " + key + " is required.")
		}
	}

	for key := range credentials {
		if !slices.Contains(requiredKeys, key) {
			return apperrors.InvalidRequest("Unsupported credential key: " + key + ".")
		}
	}

	return nil
}
