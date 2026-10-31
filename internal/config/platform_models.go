package config

import (
	"fmt"
	"os"

	"sigs.k8s.io/yaml"
)

type PlatformModelsConfig struct {
	Providers []PlatformModelProviderConfig `json:"providers"`
}

type PlatformModelProviderConfig struct {
	Name                           string                `json:"name"`
	APIFormat                      string                `json:"apiFormat"`
	BaseURL                        string                `json:"baseUrl"`
	CredentialEnvironmentVariables map[string]string     `json:"credentialEnvironmentVariables"`
	Models                         []PlatformModelConfig `json:"models"`
}

type PlatformModelConfig struct {
	Name    string            `json:"name"`
	ModelID string            `json:"modelId"`
	Spec    PlatformModelSpec `json:"spec"`
}

type PlatformModelSpec struct {
	ContextWindowLimit     int32                      `json:"contextWindowLimit"`
	MaxOutputTokens        *int32                     `json:"maxOutputTokens,omitempty"`
	DefaultMaxOutputTokens *int32                     `json:"defaultMaxOutputTokens,omitempty"`
	Capabilities           ModelCapabilitiesConfig    `json:"capabilities"`
	DisplayPricing         *ModelDisplayPricingConfig `json:"displayPricing,omitempty"`
}

type ModelCapabilitiesConfig struct {
	ToolCalling bool `json:"toolCalling"`
	Streaming   bool `json:"streaming"`
}

type ModelDisplayPricingConfig struct {
	Kind                       string  `json:"kind"`
	Currency                   string  `json:"currency"`
	InputPerMillionTokens      *string `json:"inputPerMillionTokens,omitempty"`
	OutputPerMillionTokens     *string `json:"outputPerMillionTokens,omitempty"`
	CacheReadPerMillionTokens  *string `json:"cacheReadPerMillionTokens,omitempty"`
	CacheWritePerMillionTokens *string `json:"cacheWritePerMillionTokens,omitempty"`
}

func LoadPlatformModels(path string) (*PlatformModelsConfig, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read platform models file %q: %w", path, err)
	}

	var configuration PlatformModelsConfig
	if err := yaml.UnmarshalStrict(content, &configuration); err != nil {
		return nil, fmt.Errorf("decode platform models file %q: %w", path, err)
	}

	return &configuration, nil
}
