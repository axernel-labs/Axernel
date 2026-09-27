package strandsrequest

import (
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

const modelKeyVariable = "AXERNEL_MODEL_API_KEY"

var environmentName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var (
	ErrRecoveryRequired             = errors.New("run requires a recovery decision")
	ErrCapabilityNotMapped          = errors.New("run capability is not yet mapped to Strands")
	ErrInvalidInput                 = errors.New("run input must contain exactly one of data or reply")
	ErrModelCredentialMissing       = errors.New("model credential is unavailable")
	ErrEnvironmentCredentialMissing = errors.New("tool environment credential is unavailable")
	ErrInvalidEnvironmentVariable   = errors.New("invalid tool environment variable name")
)

// Runtime contains supervisor-owned paths and the allowlisted runner environment.
type Runtime struct {
	SessionDirectory  string
	WorkingDirectory  string
	ArtifactDirectory string
	RuntimeExecutable string
	SupervisorURL     string
	BaseEnvironment   map[string]string
}

type Prepared struct {
	Request     []byte   // One JSON line for runner stdin.
	Environment []string // Complete environment passed to the child.
}

type runnerRequest struct {
	ProtocolVersion            int           `json:"protocolVersion"`
	RunID                      string        `json:"runId"`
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
	MCPServers       map[string]struct{}      `json:"mcpServers"`
	EnvironmentTools []models.EnvironmentTool `json:"environmentTools,omitempty"`
}

type submission struct {
	RuntimeExecutable string `json:"runtimeExecutable"`
	SupervisorURL     string `json:"supervisorUrl"`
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

// Build prepares an initial invocation; resuming a previous attempt needs a
// separate decision based on the session state that is actually available.
func Build(run models.Run, credentials map[string]string, runtime Runtime) (Prepared, error) {
	if run.Status.Phase != models.RunPreparing || run.Status.SessionID != nil {
		return Prepared{}, ErrRecoveryRequired
	}

	spec := run.Spec
	if len(spec.MCPServers) > 0 ||
		len(spec.Agent.Skills) > 0 ||
		len(spec.Input.Attachments) > 0 ||
		len(spec.Artifacts) > 0 {
		return Prepared{}, ErrCapabilityNotMapped
	}

	modelKey := credentials[spec.Model.CredentialRef]
	if modelKey == "" {
		return Prepared{}, ErrModelCredentialMissing
	}
	input, err := buildInput(spec.Input)
	if err != nil {
		return Prepared{}, err
	}

	toolVariables := make(map[string]string, len(spec.EnvironmentCredentials))
	for name, reference := range spec.EnvironmentCredentials {
		if !environmentName.MatchString(name) || name == modelKeyVariable {
			return Prepared{}, ErrInvalidEnvironmentVariable
		}
		value := credentials[reference.CredentialRef]
		if value == "" {
			return Prepared{}, ErrEnvironmentCredentialMissing
		}
		toolVariables[name] = value
	}
	secretNames := make([]string, 0, len(toolVariables))
	for name := range toolVariables {
		secretNames = append(secretNames, name)
	}
	slices.Sort(secretNames)

	value := runnerRequest{
		ProtocolVersion:            models.RunnerProtocolVersion,
		RunID:                      run.ID,
		SessionID:                  spec.SessionID,
		SessionDirectory:           runtime.SessionDirectory,
		WorkingDirectory:           runtime.WorkingDirectory,
		SecretEnvironmentVariables: secretNames,
		Configuration: configuration{
			Instructions:     spec.Agent.Instructions,
			OutputSchema:     spec.Agent.OutputSchema,
			MCPServers:       map[string]struct{}{},
			EnvironmentTools: spec.Agent.EnvironmentTools,
		},
		Submission: submission{
			RuntimeExecutable: runtime.RuntimeExecutable,
			SupervisorURL:     runtime.SupervisorURL,
		},
		Artifacts: artifacts{
			Directory:    runtime.ArtifactDirectory,
			Requirements: []models.ArtifactRequirement{},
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
		Environment: buildEnvironment(runtime.BaseEnvironment, modelKey, toolVariables),
	}, nil
}

func buildInput(input models.RunInput) (runnerInput, error) {
	if (len(input.Data) > 0) == (input.Reply != nil) {
		return runnerInput{}, ErrInvalidInput
	}
	return runnerInput{Data: input.Data, Reply: input.Reply}, nil
}

func buildEnvironment(runnerVariables map[string]string, modelKey string, toolVariables map[string]string) []string {
	values := make(map[string]string, len(runnerVariables)+len(toolVariables)+1)
	maps.Copy(values, runnerVariables)
	values[modelKeyVariable] = modelKey
	maps.Copy(values, toolVariables)

	environment := make([]string, 0, len(values))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		environment = append(environment, name+"="+values[name])
	}
	return environment
}
