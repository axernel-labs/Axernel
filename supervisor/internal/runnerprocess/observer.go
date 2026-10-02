package runnerprocess

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type ObserverSpec struct {
	Events       stores.RunEventStore
	Audit        stores.RunAuditStore
	Logger       logger.Logger
	OnEventSaved func(ctx context.Context, runID string, eventType models.RunnerEventType) error
}

type Observer struct {
	events       stores.RunEventStore
	audit        stores.RunAuditStore
	logger       logger.Logger
	onEventSaved func(ctx context.Context, runID string, eventType models.RunnerEventType) error
}

var _ ProcessObserver = (*Observer)(nil)

func NewObserver(spec ObserverSpec) *Observer {
	return &Observer{events: spec.Events, audit: spec.Audit, logger: spec.Logger, onEventSaved: spec.OnEventSaved}
}

// Observe blocks until the child exits. The process owner calls it in a goroutine.
func (o *Observer) Observe(ctx context.Context, runID string, runAttempt int, process Process) ProcessObservation {
	var (
		eventErr error
		auditErr error
	)
	stdout := process.Stdout()
	audit := process.Audit()
	var readers sync.WaitGroup
	readers.Go(func() {
		eventErr = o.readEvents(ctx, runID, runAttempt, stdout)
		// drain the pipe so that the runner can continue running to exit
		if eventErr != nil {
			_, _ = io.Copy(io.Discard, stdout)
		}
	})
	readers.Go(func() {
		auditErr = o.readAudit(ctx, runID, runAttempt, audit, o.audit)
		// drain the pipe so that the runner can continue running to exit
		if auditErr != nil {
			_, _ = io.Copy(io.Discard, audit)
		}
	})
	readers.Wait()
	// Wait for the runner to exit
	processErr := process.Wait()
	return ProcessObservation{
		EventCaptureError: eventErr,
		AuditCaptureError: auditErr,
		ExitError:         processErr,
	}
}

func (o *Observer) readAudit(ctx context.Context, runID string, runAttempt int, input io.Reader, records stores.RunAuditStore) error {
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

func (o *Observer) readEvents(ctx context.Context, runID string, runAttempt int, stdout io.Reader) error {
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), models.RunnerRecordMaxBytes+2)
	nextSequence := uint64(1)
	finished := false
	for scanner.Scan() {
		if len(scanner.Bytes()) > models.RunnerRecordMaxBytes {
			return fmt.Errorf("runner event exceeds %d bytes", models.RunnerRecordMaxBytes)
		}
		record, err := decodeEvent(scanner.Bytes())
		if err != nil {
			return fmt.Errorf("decode runner event %d: %w", nextSequence, err)
		}
		envelope := record.Envelope()
		if envelope.ProtocolVersion != models.RunnerProtocolVersion || envelope.RunID != runID || envelope.RunAttempt != runAttempt ||
			envelope.Sequence != nextSequence || envelope.Timestamp.IsZero() || finished {
			return fmt.Errorf("invalid runner event envelope at sequence %d", nextSequence)
		}
		if event, ok := record.(*models.RunnerExecutionFinishedEvent); ok {
			if event.Status == "" {
				return fmt.Errorf("%s is missing its status", envelope.Type)
			}
			finished = true
		}
		if err := o.events.AppendEvent(ctx, record); err != nil {
			return fmt.Errorf("save runner event %d: %w", nextSequence, err)
		}
		if err := o.onEventSaved(ctx, runID, envelope.Type); err != nil {
			o.logger.WithField("run_id", runID).Error(ctx, "notify saved runner event %s: %v", envelope.Type, err)
		}
		nextSequence++
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read runner events: %w", err)
	}
	if !finished {
		return fmt.Errorf("runner event stream ended without %s", models.RunnerEventExecutionFinished)
	}
	return nil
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
