package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

// RunEventStore uses the same database connection as the run store.
type RunEventStore struct {
	db *sql.DB
}

var _ stores.RunEventStore = (*RunEventStore)(nil)

func NewRunEventStore(store *Store) *RunEventStore {
	return &RunEventStore{db: store.db}
}

func (s *RunEventStore) AppendEvent(ctx context.Context, record models.RunnerEventRecord) error {
	encoded, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO run_events (run_id, record) VALUES (?, ?)`,
		record.Envelope().RunID, encoded)
	return err
}

func (s *RunEventStore) FirstSessionReadyEvent(ctx context.Context, runID string, runAttempt int) (*models.RunnerProgressEvent, error) {
	return s.firstProgressEvent(ctx, runID, runAttempt, models.RunnerEventSessionReady)
}

func (s *RunEventStore) FirstExecutionStartedEvent(ctx context.Context, runID string, runAttempt int) (*models.RunnerProgressEvent, error) {
	return s.firstProgressEvent(ctx, runID, runAttempt, models.RunnerEventExecutionStarted)
}

// ExecutionFinishedEvent returns nil when the attempt has no saved terminal event.
func (s *RunEventStore) ExecutionFinishedEvent(ctx context.Context, runID string, runAttempt int) (*models.RunnerExecutionFinishedEvent, error) {
	var encoded []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT record FROM run_events
		WHERE run_id = ? AND json_extract(record, '$.type') = ?
		AND json_extract(record, '$.runAttempt') = ?
		ORDER BY id LIMIT 1
	`, runID, models.RunnerEventExecutionFinished, runAttempt).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var event models.RunnerExecutionFinishedEvent
	if err := json.Unmarshal(encoded, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

func (s *RunEventStore) firstProgressEvent(ctx context.Context, runID string, runAttempt int, eventType models.RunnerEventType) (*models.RunnerProgressEvent, error) {
	var encoded []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT record FROM run_events
		WHERE run_id = ? AND json_extract(record, '$.type') = ?
		AND json_extract(record, '$.runAttempt') = ?
		ORDER BY id LIMIT 1
	`, runID, eventType, runAttempt).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var event models.RunnerProgressEvent
	if err := json.Unmarshal(encoded, &event); err != nil {
		return nil, err
	}
	return &event, nil
}
