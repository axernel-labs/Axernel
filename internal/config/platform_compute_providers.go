package config

import (
	"fmt"
	"os"

	"sigs.k8s.io/yaml"
)

type PlatformComputeProvidersConfig struct {
	DefaultProvider string                          `json:"defaultProvider"`
	Providers       []PlatformComputeProviderConfig `json:"providers"`
}

type PlatformComputeProviderConfig struct {
	MaxLifetimeMinutes             *int32                       `json:"maxLifetimeMinutes,omitempty"`
	IdleTimeoutMinutes             *int32                       `json:"idleTimeoutMinutes,omitempty"`
	PreloadImages                  bool                         `json:"preloadImages,omitempty"`
	Name                           string                       `json:"name"`
	Type                           string                       `json:"type"`
	Configuration                  ComputeProviderConfiguration `json:"configuration"`
	CredentialEnvironmentVariables map[string]string            `json:"credentialEnvironmentVariables,omitempty"`
}

type ComputeProviderConfiguration struct {
	Docker      *DockerProviderConfig      `json:"docker,omitempty"`
	Modal       *ModalProviderConfig       `json:"modal,omitempty"`
	OpenSandbox *OpenSandboxProviderConfig `json:"opensandbox,omitempty"`
}

type DockerProviderConfig struct {
	Host    string `json:"host"`
	Network string `json:"network,omitempty"`
}

type ModalProviderConfig struct {
	AppName     string `json:"appName"`
	Environment string `json:"environment,omitempty"`
}

type OpenSandboxProviderConfig struct {
	BaseURL string `json:"baseUrl"`
}

func LoadPlatformComputeProviders(path string) (*PlatformComputeProvidersConfig, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read platform compute providers file %q: %w", path, err)
	}

	var configuration PlatformComputeProvidersConfig
	if err := yaml.UnmarshalStrict(content, &configuration); err != nil {
		return nil, fmt.Errorf("decode platform compute providers file %q: %w", path, err)
	}

	return &configuration, nil
}
