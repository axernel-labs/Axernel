package strandsrequest

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/config"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

const (
	modelKeyVariable      = "AXERNEL_MODEL_API_KEY"
	mcpGatewayKeyVariable = "AXERNEL_MCP_GATEWAY_KEY"
	mcpGatewayServerName  = "bifrost"
)

var environmentName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var (
	ErrRecoveryRequired             = errors.New("run requires a recovery decision")
	ErrCapabilityNotMapped          = errors.New("run capability is not yet mapped to Strands")
	ErrInvalidInput                 = errors.New("run input must contain exactly one of data or reply")
	ErrModelCredentialMissing       = errors.New("model credential is unavailable")
	ErrMCPGatewayCredentialMissing  = errors.New("MCP gateway credential is unavailable")
	ErrEnvironmentCredentialMissing = errors.New("tool environment credential is unavailable")
	ErrInvalidEnvironmentVariable   = errors.New("invalid tool environment variable name")
)

type Prepared struct {
	Request     []byte   // One JSON line for runner stdin.
	Environment []string // Complete environment passed to the child.
}

type runnerRequest struct {
	ProtocolVersion            int           `json:"protocolVersion"`
	RunID                      string        `json:"runId"`
	RunAttempt                 int           `json:"runAttempt"`
	SessionID                  *string       `json:"sessionId,omitempty"`
	SessionDirectory           string        `json:"sessionDirectory"`
	WorkingDirectory           string        `json:"workingDirectory"`
	SecretEnvironmentVariables []string      `json:"secretEnvironmentVariables"`
	Configuration              configuration `json:"configuration"`
	Submission                 submission    `json:"submission"`
	Artifacts                  artifacts     `json:"artifacts"`
	Input                      runnerInput   `json:"input"`
	Model                      model         `json:"model"`
	Limits                     limits        `json:"limits"`
}

type configuration struct {
	Instructions     string                   `json:"instructions"`
	OutputSchema     json.RawMessage          `json:"outputSchema"`
	MCPServers       map[string]mcpServer     `json:"mcpServers"`
	EnvironmentTools []models.EnvironmentTool `json:"environmentTools,omitempty"`
}

type mcpServer struct {
	Transport       string            `json:"transport"`
	URL             string            `json:"url"`
	Headers         map[string]string `json:"headers"`
	ContinueOnError bool              `json:"continueOnError"`
}

type submission struct {
	URL string `json:"url"`
}

type artifacts struct {
	Directory    string                       `json:"directory"`
	Requirements []models.ArtifactRequirement `json:"requirements"`
}

type model struct {
	BaseURL                   string `json:"baseUrl"`
	ModelID                   string `json:"modelId"`
	APIKeyEnvironmentVariable string `json:"apiKeyEnvironmentVariable"`
	ContextWindowLimit        int32  `json:"contextWindowLimit"`
	MaxOutputTokens           *int32 `json:"maxOutputTokens,omitempty"`
}

type limits struct {
	MaxSteps int32 `json:"maxSteps"`
}

type runnerInput struct {
	Data  json.RawMessage `json:"data,omitempty"`
	Reply *models.Reply   `json:"reply,omitempty"`
}

type preparedCredentials struct {
	variables       map[string]string
	toolSecretNames []string
	mcpServers      map[string]mcpServer
}

// Build prepares an initial invocation; resuming a previous attempt needs a
// separate decision based on the session state that is actually available.
func Build(run models.Run, credentials map[string]string, runnerConfig config.RunnerConfig) (Prepared, error) {
	if run.Status.SessionID != nil ||
		run.Status.IsConditionTrue(models.RunExecutionStartedCondition) ||
		run.Status.IsConditionTrue(models.RunFailedCondition) ||
		run.Status.IsConditionTrue(models.RunCompletedCondition) {
		return Prepared{}, ErrRecoveryRequired
	}

	spec := run.Spec
	if len(spec.Agent.Skills) > 0 ||
		len(spec.Input.Attachments) > 0 {
		return Prepared{}, ErrCapabilityNotMapped
	}

	resolvedCredentials, err := prepareCredentials(spec, credentials)
	if err != nil {
		return Prepared{}, err
	}
	input, err := buildInput(spec.Input)
	if err != nil {
		return Prepared{}, err
	}

	submissionURL, err := buildSubmissionURL(runnerConfig.SupervisorURL, run.ID, run.Status.RunAttempt)
	if err != nil {
		return Prepared{}, fmt.Errorf("build submission MCP URL: %w", err)
	}

	value := runnerRequest{
		ProtocolVersion:            models.RunnerProtocolVersion,
		RunID:                      run.ID,
		RunAttempt:                 run.Status.RunAttempt,
		SessionID:                  spec.SessionID,
		SessionDirectory:           runnerConfig.SessionDirectory,
		WorkingDirectory:           runnerConfig.WorkingDirectory,
		SecretEnvironmentVariables: resolvedCredentials.toolSecretNames,
		Configuration: configuration{
			Instructions:     spec.Agent.Instructions,
			OutputSchema:     spec.Agent.OutputSchema,
			MCPServers:       resolvedCredentials.mcpServers,
			EnvironmentTools: spec.Agent.EnvironmentTools,
		},
		Submission: submission{
			URL: submissionURL,
		},
		Artifacts: artifacts{
			Directory:    runnerConfig.ArtifactDirectory,
			Requirements: append([]models.ArtifactRequirement{}, spec.Artifacts...),
		},
		Input: input,
		Model: model{
			BaseURL:                   spec.Model.BaseURL,
			ModelID:                   spec.Model.ModelID,
			APIKeyEnvironmentVariable: modelKeyVariable,
			ContextWindowLimit:        spec.Model.ContextWindowLimit,
			MaxOutputTokens:           spec.Model.MaxOutputTokens,
		},
		Limits: limits{MaxSteps: spec.Limits.MaxSteps},
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return Prepared{}, err
	}
	return Prepared{
		Request:     append(encoded, '\n'),
		Environment: buildEnvironment(runnerConfig.BaseEnvironment, resolvedCredentials.variables),
	}, nil
}

func prepareCredentials(spec models.RunSpec, credentials map[string]string) (preparedCredentials, error) {
	modelKey := credentials[spec.Model.CredentialRef]
	if modelKey == "" {
		return preparedCredentials{}, ErrModelCredentialMissing
	}
	prepared := preparedCredentials{
		variables:       map[string]string{modelKeyVariable: modelKey},
		toolSecretNames: make([]string, 0, len(spec.EnvironmentCredentials)),
		mcpServers:      make(map[string]mcpServer),
	}

	for name, reference := range spec.EnvironmentCredentials {
		if !environmentName.MatchString(name) || name == modelKeyVariable || name == mcpGatewayKeyVariable {
			return preparedCredentials{}, ErrInvalidEnvironmentVariable
		}
		value := credentials[reference.CredentialRef]
		if value == "" {
			return preparedCredentials{}, ErrEnvironmentCredentialMissing
		}
		prepared.variables[name] = value
		prepared.toolSecretNames = append(prepared.toolSecretNames, name)
	}
	slices.Sort(prepared.toolSecretNames)

	if gateway := spec.MCPGateway; gateway != nil {
		key := credentials[gateway.CredentialRef]
		if key == "" {
			return preparedCredentials{}, ErrMCPGatewayCredentialMissing
		}
		prepared.variables[mcpGatewayKeyVariable] = key
		prepared.mcpServers[mcpGatewayServerName] = mcpServer{
			Transport:       "streamable-http",
			URL:             gateway.URL,
			Headers:         map[string]string{"x-bf-vk": "${" + mcpGatewayKeyVariable + "}"},
			ContinueOnError: false,
		}
	}
	return prepared, nil
}

func buildInput(input models.RunInput) (runnerInput, error) {
	if (len(input.Data) > 0) == (input.Reply != nil) {
		return runnerInput{}, ErrInvalidInput
	}
	return runnerInput{Data: input.Data, Reply: input.Reply}, nil
}

func buildEnvironment(base, runVariables map[string]string) []string {
	values := make(map[string]string, len(base)+len(runVariables))
	maps.Copy(values, base)
	delete(values, mcpGatewayKeyVariable)
	maps.Copy(values, runVariables)

	environment := make([]string, 0, len(values))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		environment = append(environment, name+"="+values[name])
	}
	return environment
}

func buildSubmissionURL(supervisorURL string, runID string, runAttempt int) (string, error) {
	return url.JoinPath(supervisorURL,
		"internal", "v1", "runs", url.PathEscape(runID),
		"attempts", strconv.Itoa(runAttempt), "mcp",
	)
}
