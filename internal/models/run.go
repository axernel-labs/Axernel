package models

import (
	"encoding/json"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Run struct {
	CancellationRequestedAt *time.Time
	ID                      string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID               string    `gorm:"type:uuid;not null"`
	IdempotencyKey          string    `gorm:"not null"`
	RequestHash             string    `gorm:"not null"`
	Spec                    RunSpec   `gorm:"type:jsonb;serializer:json;not null"`
	Status                  RunStatus `gorm:"type:jsonb;serializer:json;not null"`
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

type RunSpec struct {
	Input          RunInput `json:"input"`
	TimeoutMinutes int32    `json:"timeoutMinutes"`
}

type RunInput struct {
	Data        json.RawMessage `json:"data,omitempty"`
	Reply       *RunReply       `json:"reply,omitempty"`
	Attachments []Attachment    `json:"attachments,omitempty"`
}

type RunReply struct {
	ToRunID string           `json:"toRunId"`
	Answers []RunReplyAnswer `json:"answers"`
}

type RunReplyAnswer struct {
	QuestionID string `json:"questionId"`
	Value      string `json:"value"`
}

type RunStatus struct {
	ComputeInstanceID    *string            `json:"computeInstanceId,omitempty"`
	ComputeInstancesUsed int                `json:"computeInstancesUsed,omitempty"`
	Phase                RunPhase           `json:"phase"`
	Conditions           []metav1.Condition `json:"conditions,omitempty"`
	Submission           *RunSubmission     `json:"submission,omitempty"`
	Artifacts            []RunArtifact      `json:"artifacts,omitempty"`
	Failure              *RunFailure        `json:"failure,omitempty"`
	ExecutionStartedAt   *time.Time         `json:"executionStartedAt,omitempty"`
	ExecutionCompletedAt *time.Time         `json:"executionCompletedAt,omitempty"`
	CompletedAt          *time.Time         `json:"completedAt,omitempty"`
}

type RunSubmission struct {
	Result           *RunResult           `json:"result,omitempty"`
	NeedsInput       *RunNeedsInput       `json:"needsInput,omitempty"`
	UnableToComplete *RunUnableToComplete `json:"unableToComplete,omitempty"`
}

type RunResult struct {
	Value json.RawMessage `json:"value"`
}

type RunNeedsInput struct {
	Questions []RunQuestion `json:"questions"`
}

type RunQuestion struct {
	ID     string `json:"id"`
	Prompt string `json:"prompt"`
}

type RunUnableToComplete struct {
	Reason string `json:"reason"`
}

type RunArtifact struct {
	Name         string `json:"name"`
	ArtifactID   string `json:"artifactId"`
	RelativePath string `json:"relativePath"`
	SizeBytes    int64  `json:"sizeBytes"`
	MediaType    string `json:"mediaType,omitempty"`
}

type RunFailure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type RunPhase string

const (
	RunPending    RunPhase = "Pending"
	RunPreparing  RunPhase = "Preparing"
	RunRunning    RunPhase = "Running"
	RunPublishing RunPhase = "Publishing"
	RunCompleted  RunPhase = "Completed"
	RunFailed     RunPhase = "Failed"
	RunCancelled  RunPhase = "Cancelled"
)

const (
	RunExecutionStartedCondition    = "ExecutionStarted"
	RunExecutionCompletedCondition  = "ExecutionCompleted"
	RunArtifactsPublishedCondition  = "ArtifactsPublished"
	RunCheckpointPublishedCondition = "CheckpointPublished"
	RunCompletedCondition           = "Completed"
	RunFailedCondition              = "Failed"
	RunCancelledCondition           = "Cancelled"
)

const RunComputeReadyCondition = "ComputeReady"

const (
	RunComputeReasonLost                 = "ComputeLost"
	RunComputeReasonDeleting             = "ComputeDeleting"
	RunComputeReasonStopped              = "ComputeStopped"
	RunComputeReasonInsufficientLifetime = "InsufficientComputeLifetime"
	RunComputeReasonInstanceCreating     = "InstanceCreating"
	RunComputeReasonInstanceStarting     = "InstanceStarting"
	RunComputeReasonInstanceRunning      = "InstanceRunning"
)

const (
	RunReasonProcessingCompleted  = "ProcessingCompleted"
	RunReasonCheckpointPublished  = "CheckpointPublished"
	RunReasonArtifactsPublished   = "ArtifactsPublished"
	RunReasonExecutionStarted     = "ExecutionStarted"
	RunReasonExecutionCompleted   = "ExecutionCompleted"
	RunReasonTerminalFailure      = "TerminalFailure"
	RunReasonCancellationRecorded = "CancellationRecorded"
)

func (s RunStatus) IsCheckpointPublished() bool {
	return meta.IsStatusConditionTrue(s.Conditions, RunCheckpointPublishedCondition)
}

func (s *RunStatus) MarkCheckpointPublished() {
	meta.SetStatusCondition(&s.Conditions, metav1.Condition{
		Type:    RunCheckpointPublishedCondition,
		Status:  metav1.ConditionTrue,
		Reason:  RunReasonCheckpointPublished,
		Message: "The checkpoint has been retained.",
	})
}

func (s RunStatus) HasExecutionStarted() bool {
	return meta.IsStatusConditionTrue(s.Conditions, RunExecutionStartedCondition)
}

func (s RunStatus) IsCompleted() bool {
	return meta.IsStatusConditionTrue(s.Conditions, RunCompletedCondition)
}

func (s RunStatus) IsFailed() bool {
	return meta.IsStatusConditionTrue(s.Conditions, RunFailedCondition)
}

func (s RunStatus) IsCancelled() bool {
	return meta.IsStatusConditionTrue(s.Conditions, RunCancelledCondition)
}

func (s RunStatus) AwaitsReply() bool {
	return s.IsCompleted() && !s.IsFailed() && !s.IsCancelled() &&
		s.Submission != nil && s.Submission.NeedsInput != nil
}
