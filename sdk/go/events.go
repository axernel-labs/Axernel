package axernel

import (
	"context"
	"iter"
	"time"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type EventType string

const (
	EventSessionReady  EventType = "session.ready"
	EventRunStarted    EventType = "execution.started"
	EventReasoning     EventType = "assistant.reasoning"
	EventMessage       EventType = "assistant.message"
	EventToolStarted   EventType = "tool.started"
	EventToolCompleted EventType = "tool.completed"
	EventRunFinished   EventType = "execution.finished"
)

type RunEvent struct {
	Type EventType
	Time time.Time

	// Text is set on EventReasoning and EventMessage. Truncated means it was too long to send in full.
	Text      string
	Truncated bool

	// ToolCallID and ToolName are set on EventToolStarted and EventToolCompleted.
	ToolCallID string
	ToolName   string

	// Status is the outcome on EventToolCompleted and EventRunFinished.
	Status string
}

type AuditType string

const (
	AuditToolInput  AuditType = "tool.input"
	AuditToolOutput AuditType = "tool.output"
)

type AuditRecord struct {
	Type       AuditType
	Time       time.Time
	ToolCallID string
	ToolName   string

	// Text is the tool's input or output, with secrets removed. Truncated means it was too long to send in full.
	Text      string
	Truncated bool

	// Status is the outcome on AuditToolOutput.
	Status string
}

// Events returns the run's activity from its beginning, then follows it live until the agent stops.
// Activity is lost when the sandbox is deleted.
func (r *Run) Events(ctx context.Context) iter.Seq2[*RunEvent, error] {
	return followStream(ctx, r, "events", newRunEvent)
}

// Audit works like Events, for what the agent sent to its tools and got back.
func (r *Run) Audit(ctx context.Context) iter.Seq2[*AuditRecord, error] {
	return followStream(ctx, r, "audit", newAuditRecord)
}

func newRunEvent(event *api.RunEvent) *RunEvent {
	return &RunEvent{
		Type:       EventType(event.Type),
		Time:       event.Timestamp,
		Text:       event.GetText(),
		Truncated:  event.GetTruncated(),
		ToolCallID: event.GetToolCallId(),
		ToolName:   event.GetToolName(),
		Status:     event.GetStatus(),
	}
}

func newAuditRecord(record *api.AuditRecord) *AuditRecord {
	return &AuditRecord{
		Type:       AuditType(record.Type),
		Time:       record.Timestamp,
		ToolCallID: record.ToolCallId,
		ToolName:   record.ToolName,
		Text:       record.Payload.Text,
		Truncated:  record.Payload.Truncated,
		Status:     record.GetStatus(),
	}
}
