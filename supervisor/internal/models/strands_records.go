package models

import (
	"bytes"
	"encoding/json"
	"time"
)

const (
	RunnerProtocolVersion = 2
	RunnerAuditVersion    = 1
	RunnerRecordMaxBytes  = 1 << 20
)

type RunnerEventType string

const (
	RunnerEventSessionReady       RunnerEventType = "session.ready"
	RunnerEventExecutionStarted   RunnerEventType = "execution.started"
	RunnerEventAssistantReasoning RunnerEventType = "assistant.reasoning"
	RunnerEventAssistantMessage   RunnerEventType = "assistant.message"
	RunnerEventToolStarted        RunnerEventType = "tool.started"
	RunnerEventToolCompleted      RunnerEventType = "tool.completed"
	RunnerEventExecutionFinished  RunnerEventType = "execution.finished"
)

type RunnerSessionMode string

const (
	RunnerSessionFresh   RunnerSessionMode = "fresh"
	RunnerSessionResumed RunnerSessionMode = "resumed"
)

type RunnerToolStatus string

const (
	RunnerToolSucceeded RunnerToolStatus = "succeeded"
	RunnerToolFailed    RunnerToolStatus = "failed"
)

type RunnerExecutionStatus string

const (
	RunnerExecutionCompleted        RunnerExecutionStatus = "completed"
	RunnerExecutionNeedsInput       RunnerExecutionStatus = "needs_input"
	RunnerExecutionUnableToComplete RunnerExecutionStatus = "unable_to_complete"
	RunnerExecutionFailed           RunnerExecutionStatus = "failed"
	RunnerExecutionCancelled        RunnerExecutionStatus = "cancelled"
)

type RunnerAuditType string

const (
	RunnerAuditToolInput  RunnerAuditType = "tool.input"
	RunnerAuditToolOutput RunnerAuditType = "tool.output"
)

// RunnerEventEnvelope holds the fields shared by runner stdout records.
type RunnerEventEnvelope struct {
	ProtocolVersion int             `json:"protocolVersion"`
	RunID           string          `json:"runId"`
	RunAttempt      int             `json:"runAttempt"`
	Sequence        uint64          `json:"sequence"`
	Timestamp       time.Time       `json:"timestamp"`
	Type            RunnerEventType `json:"type"`
}

type RunnerProgressEvent struct {
	RunnerEventEnvelope
	SessionID  *string            `json:"sessionId,omitempty"`
	Mode       *RunnerSessionMode `json:"mode,omitempty"`
	Text       *string            `json:"text,omitempty"`
	Truncated  *bool              `json:"truncated,omitempty"`
	ToolCallID *string            `json:"toolCallId,omitempty"`
	ToolName   *string            `json:"toolName,omitempty"`
}

type RunnerEventRecord interface {
	Envelope() RunnerEventEnvelope
}

func (record RunnerProgressEvent) Envelope() RunnerEventEnvelope { return record.RunnerEventEnvelope }

type RunnerToolCompletedEvent struct {
	RunnerEventEnvelope
	ToolCallID string           `json:"toolCallId"`
	ToolName   string           `json:"toolName"`
	Status     RunnerToolStatus `json:"status"`
}

func (record RunnerToolCompletedEvent) Envelope() RunnerEventEnvelope {
	return record.RunnerEventEnvelope
}

type RunnerExecutionFinishedEvent struct {
	RunnerEventEnvelope
	SessionID *string               `json:"sessionId,omitempty"`
	Status    RunnerExecutionStatus `json:"status"`
	Error     *RunnerFailure        `json:"error,omitempty"`
	Reason    *string               `json:"reason,omitempty"`
}

func (record RunnerExecutionFinishedEvent) Envelope() RunnerEventEnvelope {
	return record.RunnerEventEnvelope
}

type RunnerFailure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// RunnerAuditRecord is one protocol-v1 record from the runner's audit pipe.
type RunnerAuditRecord struct {
	AuditVersion int                `json:"auditVersion"`
	RunID        string             `json:"runId"`
	RunAttempt   int                `json:"runAttempt"`
	Sequence     uint64             `json:"sequence"`
	Timestamp    time.Time          `json:"timestamp"`
	Type         RunnerAuditType    `json:"type"`
	ToolCallID   string             `json:"toolCallId"`
	ToolName     string             `json:"toolName"`
	Status       *RunnerToolStatus  `json:"status,omitempty"`
	Payload      RunnerAuditPayload `json:"payload"`
}

type RunnerAuditPayload struct {
	Text      *string `json:"text"`
	Truncated *bool   `json:"truncated"`
}

func DecodeRunnerEvent(line []byte) (RunnerEventRecord, error) {
	var kind struct {
		Type RunnerEventType `json:"type"`
	}
	if err := json.Unmarshal(line, &kind); err != nil {
		return nil, err
	}
	var record RunnerEventRecord
	switch kind.Type {
	case RunnerEventToolCompleted:
		record = &RunnerToolCompletedEvent{}
	case RunnerEventExecutionFinished:
		record = &RunnerExecutionFinishedEvent{}
	default:
		record = &RunnerProgressEvent{}
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(record); err != nil {
		return nil, err
	}
	return record, nil
}
