package models

import (
	"encoding/json"
	"errors"
	"time"
)

var ErrInvalidSessionID = errors.New("runner session ID is empty")
var ErrSessionMismatch = errors.New("runner session ID does not match the assignment")

// Run is the supervisor's observed state for one immutable assignment.
type Run struct {
	ID     string
	Spec   RunSpec
	Status RunStatus
}

type RunPhase string

const (
	RunPreparing RunPhase = "preparing"
	RunRunning   RunPhase = "running"
	RunCompleted RunPhase = "completed"
)

type RunConditionType string

const RunAwaitingCredentials RunConditionType = "AwaitingCredentials"

type RunConditionStatus string

const (
	RunConditionTrue    RunConditionStatus = "True"
	RunConditionFalse   RunConditionStatus = "False"
	RunConditionUnknown RunConditionStatus = "Unknown"
)

type RunCondition struct {
	Type               RunConditionType   `json:"type"`
	Status             RunConditionStatus `json:"status"`
	ObservedRunAttempt int                `json:"observedRunAttempt"`
	LastTransitionTime time.Time          `json:"lastTransitionTime"`
	Reason             string             `json:"reason"`
	Message            string             `json:"message"`
}

func FindStatusCondition(conditions []RunCondition, conditionType RunConditionType) *RunCondition {
	for i := range conditions {
		if conditions[i].Type == conditionType {
			return &conditions[i]
		}
	}
	return nil
}

type RunStatus struct {
	Phase      RunPhase       `json:"phase"`
	RunAttempt int            `json:"runAttempt"`
	Conditions []RunCondition `json:"conditions,omitempty"`
	SessionID  *string        `json:"sessionId,omitempty"`
	StartedAt  *time.Time     `json:"startedAt,omitempty"`
}

// RunAssignment carries credentials for this attempt; stores only receive RunSpec.
type RunAssignment struct {
	Spec        RunSpec
	Credentials map[string]string
}

type RunSpec struct {
	SessionID              *string                        `json:"sessionId,omitempty"`
	Input                  RunInput                       `json:"input"`
	Agent                  AgentSpec                      `json:"agent"`
	Model                  ModelSpec                      `json:"model"`
	MCPGateway             *MCPGateway                    `json:"mcpGateway,omitempty"`
	EnvironmentCredentials map[string]CredentialReference `json:"environmentCredentials,omitempty"`
	Artifacts              []ArtifactRequirement          `json:"artifacts,omitempty"`
	Limits                 RunLimits                      `json:"limits"`
}

// Data and OutputSchema are the two deliberately open JSON values in the run API.
type RunInput struct {
	Data        json.RawMessage      `json:"data,omitempty"`
	Reply       *Reply               `json:"reply,omitempty"`
	Attachments []PreparedAttachment `json:"attachments,omitempty"`
}

type Reply struct {
	ToRunID string        `json:"toRunId"`
	Answers []ReplyAnswer `json:"answers"`
}

type ReplyAnswer struct {
	QuestionID string `json:"questionId"`
	Value      string `json:"value"`
}

type PreparedAttachment struct {
	Name         string  `json:"name"`
	RelativePath string  `json:"relativePath"`
	MediaType    string  `json:"mediaType"`
	SizeBytes    int64   `json:"sizeBytes"`
	SHA256       string  `json:"sha256"`
	Description  *string `json:"description,omitempty"`
}

type AgentSpec struct {
	Instructions     string            `json:"instructions"`
	OutputSchema     json.RawMessage   `json:"outputSchema"`
	Skills           []SelectedSkill   `json:"skills,omitempty"`
	EnvironmentTools []EnvironmentTool `json:"environmentTools,omitempty"`
}

type SelectedSkill struct {
	Name    string       `json:"name"`
	Archive SkillArchive `json:"archive"`
}

type SkillArchive struct {
	RelativePath string `json:"relativePath"`
	SHA256       string `json:"sha256"`
}

type EnvironmentTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ModelSpec struct {
	BaseURL            string `json:"baseUrl"`
	ModelID            string `json:"modelId"`
	CredentialRef      string `json:"credentialRef"`
	ContextWindowLimit int32  `json:"contextWindowLimit"`
	MaxOutputTokens    *int32 `json:"maxOutputTokens,omitempty"`
}

type MCPGateway struct {
	URL           string `json:"url"`
	CredentialRef string `json:"credentialRef"`
}

type CredentialReference struct {
	CredentialRef string `json:"credentialRef"`
}

type ArtifactRequirement struct {
	Name      string  `json:"name"`
	FileName  string  `json:"fileName"`
	Required  bool    `json:"required"`
	MediaType *string `json:"mediaType,omitempty"`
}

type RunLimits struct {
	MaxSteps   int32     `json:"maxSteps"`
	DeadlineAt time.Time `json:"deadlineAt"`
}
