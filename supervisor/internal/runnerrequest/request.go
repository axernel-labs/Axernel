package runnerrequest

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/axernel-labs/axernel/supervisor/internal/config"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
)

const (
	toolSecretPrefix      = "AXERNEL_TOOL_SECRET_"
	modelKeyVariable      = "AXERNEL_MODEL_API_KEY"
	mcpGatewayKeyVariable = "AXERNEL_MCP_GATEWAY_KEY"
	mcpGatewayServerName  = "axernel"
)

var environmentName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var (
	ErrSkillsNotPrepared            = errors.New("requested skills have not been prepared")
	ErrInvalidInput                 = errors.New("run input must contain exactly one of data or reply")
	ErrModelCredentialMissing       = errors.New("model credential is unavailable")
	ErrMCPGatewayCredentialMissing  = errors.New("MCP gateway credential is unavailable")
	ErrEnvironmentCredentialMissing = errors.New("tool environment credential is unavailable")
	ErrInvalidEnvironmentVariable   = errors.New("invalid tool environment variable name")
)

type Session struct {
	ID                *string
	ResumeInterrupted bool
}

type BuildSpec struct {
	Run               models.Run
	Credentials       map[string]string
	RunnerConfig      config.RunnerConfig
	Session           Session
	SkillDirectories  []string
	ArtifactDirectory string
}

type Prepared struct {
	Request     []byte   // One JSON line for runner stdin.
	Environment []string // Complete environment passed to the child.
}

type runnerRequest struct {
	ProtocolVersion            int           `json:"protocolVersion"`
	RunID                      string        `json:"runId"`
	RunAttempt                 int           `json:"runAttempt"`
	SessionID                  *string       `json:"sessionId,omitempty"`
	ResumeInterrupted          bool          `json:"resumeInterrupted,omitempty"`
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
	BuiltinTools     []string                 `json:"builtinTools,omitzero"`
	Skills           []string                 `json:"skills,omitempty"`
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
	Directory    string                        `json:"directory"`
	Requirements []models.ArtifactRequirement  `json:"requirements"`
	Dynamic      *models.DynamicArtifactPolicy `json:"dynamic,omitempty"`
}

type model struct {
	BaseURL                   string `json:"baseUrl"`
	ModelID                   string `json:"modelId"`
	APIKeyEnvironmentVariable string `json:"apiKeyEnvironmentVariable"`
	ContextWindowLimit        int32  `json:"contextWindowLimit"`
	MaxOutputTokens           *int32 `json:"maxOutputTokens,omitempty"`
	ReasoningEffort           string `json:"reasoningEffort,omitempty"`
}

type limits struct {
	MaxSteps   int32     `json:"maxSteps"`
	DeadlineAt time.Time `json:"deadlineAt,omitzero"`
}

type attachment struct {
	Name        string  `json:"name"`
	Path        string  `json:"path"`
	MediaType   string  `json:"mediaType"`
	SizeBytes   *int64  `json:"sizeBytes,omitempty"`
	SHA256      *string `json:"sha256,omitempty"`
	Description *string `json:"description,omitempty"`
}

type runnerInput struct {
	Data               json.RawMessage `json:"data,omitempty"`
	Reply              *models.Reply   `json:"reply,omitempty"`
	SessionAttachments []attachment    `json:"sessionAttachments,omitempty"`
	RunAttachments     []attachment    `json:"runAttachments,omitempty"`
}

type preparedCredentials struct {
	variables       map[string]string
	toolSecretNames []string
	mcpServers      map[string]mcpServer
}

// Build maps the assignment, selected session, and prepared skill directories into a runner request.
func Build(spec BuildSpec) (Prepared, error) {
	run := spec.Run
	runSpec := run.Spec
	if len(runSpec.Agent.Skills) > 0 && len(spec.SkillDirectories) == 0 {
		return Prepared{}, ErrSkillsNotPrepared
	}

	resolvedCredentials, err := prepareCredentials(runSpec, spec.Credentials)
	if err != nil {
		return Prepared{}, err
	}
	input, err := buildInput(runSpec.Input)
	if err != nil {
		return Prepared{}, err
	}

	submissionURL, err := buildSubmissionURL(spec.RunnerConfig.SupervisorURL, run.ID, run.Status.RunAttempt)
	if err != nil {
		return Prepared{}, fmt.Errorf("build submission MCP URL: %w", err)
	}

	value := runnerRequest{
		ProtocolVersion:            models.RunnerProtocolVersion,
		RunID:                      run.ID,
		RunAttempt:                 run.Status.RunAttempt,
		SessionID:                  spec.Session.ID,
		ResumeInterrupted:          spec.Session.ResumeInterrupted,
		SessionDirectory:           spec.RunnerConfig.SessionDirectory,
		WorkingDirectory:           spec.RunnerConfig.WorkingDirectory,
		SecretEnvironmentVariables: resolvedCredentials.toolSecretNames,
		Configuration: configuration{
			BuiltinTools:     runSpec.Agent.BuiltinTools,
			Skills:           spec.SkillDirectories,
			Instructions:     runSpec.Agent.Instructions,
			OutputSchema:     runSpec.Agent.OutputSchema,
			MCPServers:       resolvedCredentials.mcpServers,
			EnvironmentTools: runSpec.Agent.EnvironmentTools,
		},
		Submission: submission{
			URL: submissionURL,
		},
		Artifacts: artifacts{
			Directory:    spec.ArtifactDirectory,
			Requirements: append([]models.ArtifactRequirement{}, runSpec.Artifacts...),
			Dynamic:      runSpec.DynamicArtifacts,
		},
		Input: input,
		Model: model{
			BaseURL:                   runSpec.Model.BaseURL,
			ModelID:                   runSpec.Model.ModelID,
			APIKeyEnvironmentVariable: modelKeyVariable,
			ContextWindowLimit:        runSpec.Model.ContextWindowLimit,
			MaxOutputTokens:           runSpec.Model.MaxOutputTokens,
			ReasoningEffort:           spec.RunnerConfig.ReasoningEffort,
		},
		Limits: limits{MaxSteps: runSpec.Limits.MaxSteps, DeadlineAt: runSpec.Limits.DeadlineAt},
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return Prepared{}, err
	}
	return Prepared{
		Request:     append(encoded, '\n'),
		Environment: buildEnvironment(spec.RunnerConfig.BaseEnvironment, resolvedCredentials.variables),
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
		if !environmentName.MatchString(name) || strings.HasPrefix(strings.ToUpper(name), "AXERNEL_") {
			return preparedCredentials{}, ErrInvalidEnvironmentVariable
		}
		value := credentials[reference.CredentialRef]
		if value == "" {
			return preparedCredentials{}, ErrEnvironmentCredentialMissing
		}
		// Keep interpreter settings out of the runner startup environment.
		prepared.variables[toolSecretPrefix+name] = value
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
	return runnerInput{
		Data:               input.Data,
		Reply:              input.Reply,
		SessionAttachments: buildAttachments(input.SessionAttachments),
		RunAttachments:     buildAttachments(input.Attachments),
	}, nil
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

func buildAttachments(source []models.PreparedAttachment) []attachment {
	result := make([]attachment, 0, len(source))
	for _, item := range source {
		result = append(result, attachment{
			Name:        item.Name,
			Path:        item.Path,
			MediaType:   item.MediaType,
			SizeBytes:   item.SizeBytes,
			SHA256:      item.SHA256,
			Description: item.Description,
		})
	}
	return result
}
