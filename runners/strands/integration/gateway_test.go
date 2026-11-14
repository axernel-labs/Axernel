//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Bifrost resolves env.* references. No upstream credential is written to disk.
const bifrostConfig = `{
  "config_store": {"enabled": true, "type": "sqlite", "config": {"path": "/app/data/config.db"}},
  "logs_store": {"enabled": true, "type": "sqlite", "config": {"path": "/app/data/logs.db"}},
  "client": {
    "allowed_origins": ["*"],
    "enable_logging": true,
    "disable_content_logging": true,
    "enforce_auth_on_inference": true,
    "initial_pool_size": 16,
    "log_retention_days": 1,
    "max_request_body_size_mb": 10
  },
  "providers": {
    "openrouter": {
      "keys": [{
        "id": "integration-openrouter",
        "name": "integration-openrouter",
        "value": "env.OPENROUTER_API_KEY",
        "weight": 1,
        "models": ["deepseek/deepseek-v4.1-flash"]
      }],
      "network_config": {"default_request_timeout_in_seconds": 120}
    }
  },
  "mcp": {"client_configs": [], "max_protocol_version": "2025-11-25"},
  "governance": {"auth_config": {"is_enabled": false}},
  "plugins": [{"name": "governance", "enabled": true, "config": {"is_vk_mandatory": true}}]
}`

const bifrostImage = "maximhq/bifrost:v2.5.1@sha256:5ec9873acaf1687556b6e4dd854b92b539d9debf87a5a683b66338648b84d3c8"
const modelName = "openrouter/deepseek/deepseek-v4.1-flash"

type gateway struct {
	URL      string
	ModelKey string
	MCPKey   string
}

func startGateway(ctx context.Context, stateDir, githubToken string) (gateway, func(), error) {
	if err := os.WriteFile(filepath.Join(stateDir, "config.json"), []byte(bifrostConfig), 0o600); err != nil {
		return gateway{}, nil, err
	}

	name := fmt.Sprintf("axernel-strands-test-%d", time.Now().UnixNano())
	command := exec.CommandContext(ctx, "docker", "run", "--rm", "-d", "--name", name,
		"-p", "127.0.0.1::8080", "-v", stateDir+":/app/data",
		"-e", "OPENROUTER_API_KEY", "-e", "BIFROST_GITHUB_AUTH", bifrostImage)
	command.Env = append(os.Environ(), "BIFROST_GITHUB_AUTH=Bearer "+githubToken)
	if output, err := command.CombinedOutput(); err != nil {
		return gateway{}, nil, fmt.Errorf("start Bifrost: %w: %s", err, output)
	}
	stop := func() { _ = exec.Command("docker", "rm", "-f", name).Run() }

	portOutput, err := exec.CommandContext(ctx, "docker", "port", name, "8080/tcp").Output()
	if err != nil {
		stop()
		return gateway{}, nil, fmt.Errorf("read Bifrost port: %w", err)
	}
	baseURL := "http://" + strings.TrimSpace(string(portOutput))
	if err := waitForGateway(ctx, baseURL); err != nil {
		stop()
		return gateway{}, nil, err
	}
	clients, err := mcpClientNames(ctx, baseURL)
	if err != nil {
		stop()
		return gateway{}, nil, fmt.Errorf("list initial MCP clients: %w", err)
	}
	if len(clients) != 0 {
		stop()
		return gateway{}, nil, fmt.Errorf("Bifrost started with %d MCP clients; expected none", len(clients))
	}
	github := mcpClientRegistration{
		ClientID:         "github",
		Name:             "github",
		ConnectionType:   "http",
		ConnectionString: "https://api.githubcopilot.com/mcp/readonly",
		AuthType:         "headers",
		Headers:          map[string]string{"Authorization": "env.BIFROST_GITHUB_AUTH"},
		ToolsToExecute:   []string{"issue_read"},
	}
	if err := registerMCPClient(ctx, baseURL, github); err != nil {
		stop()
		return gateway{}, nil, fmt.Errorf("register GitHub MCP client: %w", err)
	}
	clients, err = mcpClientNames(ctx, baseURL)
	if err != nil {
		stop()
		return gateway{}, nil, fmt.Errorf("list registered MCP clients: %w", err)
	}
	if len(clients) != 1 || clients[0] != "github" {
		stop()
		return gateway{}, nil, fmt.Errorf("expected only the dynamically registered GitHub MCP client, got %v", clients)
	}

	modelKey, err := createVirtualKey(ctx, baseURL, map[string]any{
		"name": "strands-model",
		"provider_configs": []any{map[string]any{
			"provider": "openrouter", "allowed_models": []string{"deepseek/deepseek-v4.1-flash"},
			"key_ids": []string{"integration-openrouter"},
		}},
	})
	if err != nil {
		stop()
		return gateway{}, nil, fmt.Errorf("create model virtual key: %w", err)
	}
	mcpKey, err := createVirtualKey(ctx, baseURL, map[string]any{
		"name": "strands-mcp",
		"mcp_configs": []any{map[string]any{
			"mcp_client_name": "github", "tools_to_execute": []string{"issue_read"},
		}},
	})
	if err != nil {
		stop()
		return gateway{}, nil, fmt.Errorf("create MCP virtual key: %w", err)
	}
	return gateway{URL: baseURL, ModelKey: modelKey, MCPKey: mcpKey}, stop, nil
}

type mcpClientRegistration struct {
	ClientID         string            `json:"client_id"`
	Name             string            `json:"name"`
	ConnectionType   string            `json:"connection_type"`
	ConnectionString string            `json:"connection_string"`
	AuthType         string            `json:"auth_type"`
	Headers          map[string]string `json:"headers"`
	ToolsToExecute   []string          `json:"tools_to_execute"`
}

func registerMCPClient(ctx context.Context, baseURL string, input mcpClientRegistration) error {
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/mcp/client", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: 30 * time.Second}).Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	var result struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK || result.Status != "success" {
		return fmt.Errorf("Bifrost returned HTTP %d with status %q", response.StatusCode, result.Status)
	}
	return nil
}

func mcpClientNames(ctx context.Context, baseURL string) ([]string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/mcp/clients", nil)
	if err != nil {
		return nil, err
	}
	response, err := (&http.Client{Timeout: 10 * time.Second}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Bifrost returned HTTP %d", response.StatusCode)
	}
	var result struct {
		Clients []struct {
			Config struct {
				Name string `json:"name"`
			} `json:"config"`
		} `json:"clients"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(result.Clients))
	for _, client := range result.Clients {
		names = append(names, client.Config.Name)
	}
	return names, nil
}

func waitForGateway(ctx context.Context, baseURL string) error {
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		request, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/health", nil)
		response, err := client.Do(request)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("Bifrost did not become healthy: %w", ctx.Err())
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func createVirtualKey(ctx context.Context, baseURL string, input map[string]any) (string, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		baseURL+"/api/governance/virtual-keys",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	result, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Bifrost returned HTTP %d: %s", response.StatusCode, result)
	}
	var decoded struct {
		VirtualKey struct {
			Value string `json:"value"`
		} `json:"virtual_key"`
	}
	if err := json.Unmarshal(result, &decoded); err != nil {
		return "", err
	}
	if decoded.VirtualKey.Value == "" {
		return "", fmt.Errorf("Bifrost created a virtual key without returning its value")
	}
	return decoded.VirtualKey.Value, nil
}
