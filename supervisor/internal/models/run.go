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

// RunDetails combines the run row with its current attempt's accepted submission.
type RunDetails struct {
	Run        Run
	Submission *AcceptedSubmission
}

type RunConditionType string

const (
	RunAwaitingCredentialsCondition RunConditionType = "AwaitingCredentials"
	RunInterruptedCondition         RunConditionType = "Interrupted"
	RunCancelledCondition           RunConditionType = "Cancelled"
	RunCompletedCondition           RunConditionType = "Completed"
	RunFailedCondition              RunConditionType = "Failed"
	RunExecutionCompletedCondition  RunConditionType = "ExecutionCompleted"
	RunExecutionStartedCondition    RunConditionType = "ExecutionStarted"
	RunCheckpointReadyCondition     RunConditionType = "CheckpointReady"
)

const (
	RunCheckpointPendingReason       = "CheckpointPending"
	RunCheckpointCapturingReason     = "CheckpointCapturing"
	RunCheckpointCaptureFailedReason = "CheckpointCaptureFailed"
	RunCheckpointCapturedReason      = "CheckpointCaptured"
)

type RunFailureCode string

const (
	RunFailureRunnerProtocol       RunFailureCode = "RUNNER_PROTOCOL_FAILED"
	RunFailureInitialization       RunFailureCode = "INITIALIZATION_FAILED"
	RunFailureEventCapture         RunFailureCode = "EVENT_CAPTURE_FAILED"
	RunFailureAuditCapture         RunFailureCode = "AUDIT_CAPTURE_FAILED"
	RunFailureAttemptsExhausted    RunFailureCode = "RUN_ATTEMPTS_EXHAUSTED"
	RunFailureDeadlineExceeded     RunFailureCode = "DEADLINE_EXCEEDED"
	RunFailureAttachmentValidation RunFailureCode = "ATTACHMENT_VALIDATION_FAILED"
	RunFailureSkillResolution      RunFailureCode = "SKILL_RESOLUTION_FAILED"
)

type RunFailure struct {
	Code    RunFailureCode `json:"code"`
	Message string         `json:"message"`
}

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

func SetStatusCondition(conditions *[]RunCondition, condition RunCondition) {
	existing := FindStatusCondition(*conditions, condition.Type)
	if existing == nil {
		*conditions = append(*conditions, condition)
		return
	}
	if existing.Status == condition.Status {
		condition.LastTransitionTime = existing.LastTransitionTime
	}
	*existing = condition
}

type RunCheckpoint struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"sizeBytes"`
}

type RunStatus struct {
	CancellationRequestedAt *time.Time     `json:"cancellationRequestedAt,omitempty"`
	Checkpoint              *RunCheckpoint `json:"checkpoint,omitempty"`
	SubmissionAttempts      int            `json:"submissionAttempts"`
	RunAttempt              int            `json:"runAttempt"`
	Conditions              []RunCondition `json:"conditions,omitempty"`
	SessionID               *string        `json:"sessionId,omitempty"`
	StartedAt               *time.Time     `json:"startedAt,omitempty"`
	Failure                 *RunFailure    `json:"failure,omitempty"`
}

// RunStatusUpdate merges conditions and replaces non-nil failure or checkpoint details.
type RunStatusUpdate struct {
	Conditions []RunCondition
	Failure    *RunFailure
	Checkpoint *RunCheckpoint
}

// IsConditionTrue only considers an observation for the current attempt.
func (s RunStatus) IsConditionTrue(conditionType RunConditionType) bool {
	condition := FindStatusCondition(s.Conditions, conditionType)
	return condition != nil && condition.Status == RunConditionTrue && condition.ObservedRunAttempt == s.RunAttempt
}

// RunAssignment carries credentials for this attempt; stores only receive RunSpec.
type RunAssignment struct {
	Spec        RunSpec
	Credentials map[string]string
}

type RunSpec struct {
	CaptureCheckpointArchive bool                           `json:"captureCheckpointArchive"`
	SessionID                *string                        `json:"sessionId,omitempty"`
	Input                    RunInput                       `json:"input"`
	Agent                    AgentSpec                      `json:"agent"`
	Model                    ModelSpec                      `json:"model"`
	MCPGateway               *MCPGateway                    `json:"mcpGateway,omitempty"`
	EnvironmentCredentials   map[string]CredentialReference `json:"environmentCredentials,omitempty"`
	Artifacts                []ArtifactRequirement          `json:"artifacts,omitempty"`
	DynamicArtifacts         *DynamicArtifactPolicy         `json:"dynamicArtifacts,omitempty"`
	Limits                   RunLimits                      `json:"limits"`
}

// Data and OutputSchema are the two deliberately open JSON values in the run API.
type RunInput struct {
	Data               json.RawMessage      `json:"data,omitempty"`
	Reply              *Reply               `json:"reply,omitempty"`
	SessionAttachments []PreparedAttachment `json:"sessionAttachments,omitempty"`
	Attachments        []PreparedAttachment `json:"attachments,omitempty"`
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
	Name        string  `json:"name"`
	Path        string  `json:"path"`
	MediaType   string  `json:"mediaType"`
	SizeBytes   *int64  `json:"sizeBytes,omitempty"`
	SHA256      *string `json:"sha256,omitempty"`
	Description *string `json:"description,omitempty"`
}

type AgentRunner string

const (
	AgentRunnerPi      AgentRunner = "pi"
	AgentRunnerStrands AgentRunner = "strands"
)

type AgentSpec struct {
	Runner           AgentRunner       `json:"runner"`
	BuiltinTools     []string          `json:"builtinTools,omitzero"`
	Instructions     string            `json:"instructions"`
	OutputSchema     json.RawMessage   `json:"outputSchema"`
	Skills           []SkillSource     `json:"skills,omitempty"`
	EnvironmentTools []EnvironmentTool `json:"environmentTools,omitempty"`
}

type SkillSource struct {
	Archive *SkillArchive   `json:"archive,omitempty"`
	Git     *GitSkillSource `json:"git,omitempty"`
}

type GitSkillSource struct {
	URL  string `json:"url"`
	Ref  string `json:"ref"`
	Path string `json:"path,omitempty"`
}

type SkillArchive struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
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

type DynamicArtifactPolicy struct {
	MinFiles int32  `json:"minFiles"`
	MaxFiles *int32 `json:"maxFiles,omitempty"`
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
