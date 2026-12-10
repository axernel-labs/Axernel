package clientcmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	yamlv3 "gopkg.in/yaml.v3"
	"sigs.k8s.io/yaml"
)

type agentManifest struct {
	Version     string               `json:"version"`
	Name        string               `json:"name"`
	Description *string              `json:"description"`
	Model       string               `json:"model"`
	Environment string               `json:"environment"`
	Spec        *api.CreateAgentSpec `json:"spec"`
}

func readAgentManifest(path string) (agentManifest, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return agentManifest{}, fmt.Errorf("read agent file %q: %w", path, err)
	}

	decoder := yamlv3.NewDecoder(bytes.NewReader(content))
	var document yamlv3.Node
	if err := decoder.Decode(&document); err != nil {
		return agentManifest{}, fmt.Errorf("decode agent file %q: %w", path, err)
	}
	if err := decoder.Decode(&document); !errors.Is(err, io.EOF) {
		return agentManifest{}, fmt.Errorf("agent file %q must contain one YAML document", path)
	}

	var manifest agentManifest
	if err := yaml.UnmarshalStrict(content, &manifest); err != nil {
		return agentManifest{}, fmt.Errorf("decode agent file %q: %w", path, err)
	}
	switch {
	case manifest.Version != "v1":
		return agentManifest{}, fmt.Errorf("agent file %q must set version to v1", path)
	case strings.TrimSpace(manifest.Name) == "":
		return agentManifest{}, fmt.Errorf("agent file %q must set name", path)
	case manifest.Spec == nil:
		return agentManifest{}, fmt.Errorf("agent file %q must set spec", path)
	default:
		return manifest, nil
	}
}
