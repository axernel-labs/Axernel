package computeprovider

import (
	"net/url"
	"path"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func ValidateConfiguration(
	providerType models.ComputeProviderType,
	configuration models.ComputeProviderConfiguration,
) error {
	if err := validateSingleConfiguration(configuration); err != nil {
		return err
	}

	switch providerType {
	case models.ComputeProviderDocker:
		if configuration.Docker == nil {
			return apperrors.InvalidRequest("Docker configuration is required.")
		}
		return validateDockerHost(configuration.Docker.Host)

	case models.ComputeProviderModal:
		if configuration.Modal == nil {
			return apperrors.InvalidRequest("Modal configuration is required.")
		}
		return validateModalConfiguration(*configuration.Modal)

	case models.ComputeProviderOpenSandbox:
		if configuration.OpenSandbox == nil {
			return apperrors.InvalidRequest("OpenSandbox configuration is required.")
		}
		return validateOpenSandboxURL(configuration.OpenSandbox.BaseURL)

	default:
		return apperrors.InvalidRequest("Compute provider type is unsupported.")
	}
}

func validateSingleConfiguration(configuration models.ComputeProviderConfiguration) error {
	configured := []bool{
		configuration.Docker != nil,
		configuration.Modal != nil,
		configuration.OpenSandbox != nil,
	}

	count := 0
	for _, present := range configured {
		if present {
			count++
		}
	}

	if count != 1 {
		return apperrors.InvalidRequest("Exactly one compute provider configuration is required.")
	}

	return nil
}

func validateDockerHost(host string) error {
	address, err := url.Parse(host)
	if err != nil {
		return apperrors.InvalidRequest("Docker host must be a local Unix socket URL.")
	}

	if address.Scheme != "unix" ||
		address.Host != "" ||
		!path.IsAbs(address.Path) ||
		address.Path == "/" ||
		address.User != nil ||
		address.RawQuery != "" ||
		address.Fragment != "" {
		return apperrors.InvalidRequest("Docker host must be a local Unix socket URL.")
	}

	return nil
}

func validateModalConfiguration(configuration models.ModalProviderConfiguration) error {
	if strings.TrimSpace(configuration.AppName) == "" {
		return apperrors.InvalidRequest("Modal app name is required.")
	}

	return nil
}

func validateOpenSandboxURL(baseURL string) error {
	address, err := url.Parse(baseURL)
	if err != nil {
		return apperrors.InvalidRequest("OpenSandbox base URL must be an absolute HTTP or HTTPS URL.")
	}

	if (address.Scheme != "http" && address.Scheme != "https") ||
		address.Hostname() == "" ||
		address.User != nil ||
		address.RawQuery != "" ||
		address.Fragment != "" {
		return apperrors.InvalidRequest(
			"OpenSandbox base URL must use HTTP or HTTPS without credentials, query parameters, or a fragment.",
		)
	}

	return nil
}
