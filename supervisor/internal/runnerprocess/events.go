package runnerprocess

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

func readEvents(ctx context.Context, runID string, runAttempt int, stdout io.Reader, records stores.RunEventStore) (models.RunnerExecutionStatus, error) {
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), models.RunnerRecordMaxBytes+2)
	nextSequence := uint64(1)
	terminalStatus := models.RunnerExecutionStatus("")
	for scanner.Scan() {
		if len(scanner.Bytes()) > models.RunnerRecordMaxBytes {
			return "", fmt.Errorf("runner event exceeds %d bytes", models.RunnerRecordMaxBytes)
		}
		record, err := decodeEvent(scanner.Bytes())
		if err != nil {
			return "", fmt.Errorf("decode runner event %d: %w", nextSequence, err)
		}
		envelope := record.Envelope()
		if envelope.ProtocolVersion != models.RunnerProtocolVersion || envelope.RunID != runID || envelope.RunAttempt != runAttempt ||
			envelope.Sequence != nextSequence || envelope.Timestamp.IsZero() || terminalStatus != "" {
			return "", fmt.Errorf("invalid runner event envelope at sequence %d", nextSequence)
		}
		if finished, ok := record.(*models.RunnerExecutionFinishedEvent); ok {
			if finished.Status == "" {
				return "", fmt.Errorf("%s is missing its status", envelope.Type)
			}
			terminalStatus = finished.Status
		}
		if err := records.AppendEvent(ctx, record); err != nil {
			return "", fmt.Errorf("save runner event %d: %w", nextSequence, err)
		}
		nextSequence++
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read runner events: %w", err)
	}
	if terminalStatus == "" {
		return "", fmt.Errorf("runner event stream ended without %s", models.RunnerEventExecutionFinished)
	}
	return terminalStatus, nil
}

func decodeEvent(line []byte) (models.RunnerEventRecord, error) {
	var kind struct {
		Type models.RunnerEventType `json:"type"`
	}
	if err := json.Unmarshal(line, &kind); err != nil {
		return nil, err
	}
	var record models.RunnerEventRecord
	switch kind.Type {
	case models.RunnerEventToolCompleted:
		record = &models.RunnerToolCompletedEvent{}
	case models.RunnerEventExecutionFinished:
		record = &models.RunnerExecutionFinishedEvent{}
	default:
		record = &models.RunnerProgressEvent{}
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(record); err != nil {
		return nil, err
	}
	return record, nil
}
