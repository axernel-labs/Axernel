package runnerprocess

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type Observer struct {
	events stores.RunEventStore
	audit  stores.RunAuditStore
}

var _ ProcessObserver = (*Observer)(nil)

func NewObserver(events stores.RunEventStore, audit stores.RunAuditStore) *Observer {
	return &Observer{events: events, audit: audit}
}

// Observe blocks until the child exits. The process owner calls it in a goroutine.
func (o *Observer) Observe(ctx context.Context, runID string, runAttempt int, process Process) Observation {
	var (
		status   models.RunnerExecutionStatus
		eventErr error
		auditErr error
	)
	stdout := process.Stdout()
	audit := process.Audit()
	var readers sync.WaitGroup
	readers.Go(func() {
		status, eventErr = readEvents(ctx, runID, runAttempt, stdout, o.events)
		// drain the pipe so that the runner can continue running to exit
		if eventErr != nil {
			_, _ = io.Copy(io.Discard, stdout)
		}
	})
	readers.Go(func() {
		auditErr = readAudit(ctx, runID, runAttempt, audit, o.audit)
		// drain the pipe so that the runner can continue running to exit
		if auditErr != nil {
			_, _ = io.Copy(io.Discard, audit)
		}
	})
	readers.Wait()
	// Wait for the runner to exit
	processErr := process.Wait()
	return Observation{
		TerminalStatus: status,
		EventError:     eventErr,
		AuditError:     auditErr,
		ProcessError:   processErr,
	}
}

func readAudit(ctx context.Context, runID string, runAttempt int, input io.Reader, records stores.RunAuditStore) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), models.RunnerRecordMaxBytes+2)
	nextSequence := uint64(1)
	for scanner.Scan() {
		if len(scanner.Bytes()) > models.RunnerRecordMaxBytes {
			return fmt.Errorf("runner audit record exceeds %d bytes", models.RunnerRecordMaxBytes)
		}
		var record models.RunnerAuditRecord
		decoder := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&record); err != nil {
			return fmt.Errorf("decode runner audit record %d: %w", nextSequence, err)
		}
		if record.AuditVersion != models.RunnerAuditVersion || record.RunID != runID || record.RunAttempt != runAttempt ||
			record.Sequence != nextSequence || record.Timestamp.IsZero() {
			return fmt.Errorf("invalid runner audit record at sequence %d", nextSequence)
		}
		if err := records.AppendAudit(ctx, record); err != nil {
			return fmt.Errorf("save runner audit record %d: %w", nextSequence, err)
		}
		nextSequence++
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read runner audit records: %w", err)
	}
	return nil
}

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
