package config

import (
	"fmt"
	"os"

	"sigs.k8s.io/yaml"
)

type PlatformEnvironmentsConfig struct {
	Environments []PlatformEnvironmentConfig `json:"environments"`
}

type PlatformEnvironmentConfig struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Spec        PlatformEnvironmentSpec `json:"spec"`
}

type PlatformEnvironmentSpec struct {
	Image     string                     `json:"image"`
	Resources EnvironmentResourcesConfig `json:"resources"`
	Variables map[string]string          `json:"variables,omitempty"`
	Tools     []EnvironmentToolConfig    `json:"tools,omitempty"`
}

type EnvironmentResourcesConfig struct {
	CPU       int32 `json:"cpu"`
	MemoryMiB int32 `json:"memoryMiB"`
}

type EnvironmentToolConfig struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func LoadPlatformEnvironments(path string) (*PlatformEnvironmentsConfig, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read platform environments file %q: %w", path, err)
	}

	var configuration PlatformEnvironmentsConfig
	if err := yaml.UnmarshalStrict(content, &configuration); err != nil {
		return nil, fmt.Errorf("decode platform environments file %q: %w", path, err)
	}

	return &configuration, nil
}
