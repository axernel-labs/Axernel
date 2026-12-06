package presenters

import (
	"fmt"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/pkg/stream"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

func PresentRunEvent(record stream.Record[models.RunnerEventRecord]) (api.RunEvent, error) {
	envelope := record.Value.Envelope()
	response := api.RunEvent{
		RunId:      envelope.RunID,
		RunAttempt: int32(envelope.RunAttempt),
		Sequence:   record.Cursor,
		Timestamp:  envelope.Timestamp,
		Type:       string(envelope.Type),
	}
	switch event := record.Value.(type) {
	case *models.RunnerProgressEvent:
		return presentProgressEvent(response, *event), nil
	case models.RunnerProgressEvent:
		return presentProgressEvent(response, event), nil
	case *models.RunnerToolCompletedEvent:
		return presentToolCompletedEvent(response, *event), nil
	case models.RunnerToolCompletedEvent:
		return presentToolCompletedEvent(response, event), nil
	case *models.RunnerExecutionFinishedEvent:
		return presentExecutionFinishedEvent(response, *event), nil
	case models.RunnerExecutionFinishedEvent:
		return presentExecutionFinishedEvent(response, event), nil
	default:
		return api.RunEvent{}, fmt.Errorf("unsupported runner event record %T", record.Value)
	}
}

func presentProgressEvent(response api.RunEvent, event models.RunnerProgressEvent) api.RunEvent {
	response.SessionId = event.SessionID
	response.Text = event.Text
	response.Truncated = event.Truncated
	response.ToolCallId = event.ToolCallID
	response.ToolName = event.ToolName
	if event.Mode != nil {
		mode := string(*event.Mode)
		response.Mode = &mode
	}
	return response
}

func presentToolCompletedEvent(response api.RunEvent, event models.RunnerToolCompletedEvent) api.RunEvent {
	response.ToolCallId = &event.ToolCallID
	response.ToolName = &event.ToolName
	status := string(event.Status)
	response.Status = &status
	return response
}

func presentExecutionFinishedEvent(response api.RunEvent, event models.RunnerExecutionFinishedEvent) api.RunEvent {
	response.SessionId = event.SessionID
	response.Reason = event.Reason
	status := string(event.Status)
	response.Status = &status
	if event.Error != nil {
		response.Error = &api.SupervisorRunFailure{Code: event.Error.Code, Message: event.Error.Message}
	}
	return response
}

func PresentAuditRecord(record stream.Record[models.RunnerAuditRecord]) (api.AuditRecord, error) {
	audit := record.Value
	if audit.Payload.Text == nil || audit.Payload.Truncated == nil {
		return api.AuditRecord{}, fmt.Errorf("audit record %d is missing payload text or truncation flag", record.Cursor)
	}
	response := api.AuditRecord{
		RunId:      audit.RunID,
		RunAttempt: int32(audit.RunAttempt),
		Sequence:   record.Cursor,
		Timestamp:  audit.Timestamp,
		Type:       string(audit.Type),
		ToolCallId: audit.ToolCallID,
		ToolName:   audit.ToolName,
		Payload: api.AuditPayload{
			Text:      *audit.Payload.Text,
			Truncated: *audit.Payload.Truncated,
		},
	}
	if audit.Status != nil {
		status := string(*audit.Status)
		response.Status = &status
	}
	return response, nil
}
