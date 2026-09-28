package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("SQLite path is required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(absolute, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute)}
	options := url.Values{}
	options.Add("_pragma", "busy_timeout(5000)")
	options.Add("_pragma", "journal_mode(WAL)")
	options.Add("_pragma", "synchronous(FULL)")
	options.Add("_pragma", "foreign_keys(ON)")
	dsn.RawQuery = options.Encode()
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS runs (
		id TEXT PRIMARY KEY,
		spec BLOB NOT NULL,
		status BLOB NOT NULL
	)`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize run store: %w", err)
	}
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS run_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id TEXT NOT NULL REFERENCES runs(id),
			record BLOB NOT NULL CHECK (json_valid(record))
		)`,
		`CREATE TABLE IF NOT EXISTS run_audit (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id TEXT NOT NULL REFERENCES runs(id),
			record BLOB NOT NULL CHECK (json_valid(record))
		)`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("initialize run streams: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Create inserts a run or returns the existing run when its spec matches.
func (s *Store) Create(ctx context.Context, run models.Run) (models.Run, bool, error) {
	encodedSpec, err := json.Marshal(run.Spec)
	if err != nil {
		return models.Run{}, false, err
	}
	encodedStatus, err := json.Marshal(run.Status)
	if err != nil {
		return models.Run{}, false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Run{}, false, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx,
		`INSERT INTO runs (id, spec, status) VALUES (?, ?, ?) ON CONFLICT(id) DO NOTHING`,
		run.ID, encodedSpec, encodedStatus)
	if err != nil {
		return models.Run{}, false, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return models.Run{}, false, err
	}
	storedRun, saved, err := get(ctx, tx, run.ID)
	if err != nil {
		return models.Run{}, false, err
	}
	if !bytes.Equal(saved, encodedSpec) {
		return models.Run{}, false, stores.ErrConflict
	}
	if err := tx.Commit(); err != nil {
		return models.Run{}, false, err
	}
	return storedRun, count == 1, nil
}

func (s *Store) Get(ctx context.Context, runID string) (models.Run, error) {
	run, _, err := get(ctx, s.db, runID)
	return run, err
}

// ListActiveIDs returns runs that still need reconciliation.
func (s *Store) ListActiveIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id FROM runs
		WHERE json_extract(status, '$.phase') IN (?, ?)
		ORDER BY id
	`, models.RunPreparing, models.RunRunning)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *Store) RecordSessionReady(ctx context.Context, runID, sessionID string) error {
	var updatedID string
	err := s.db.QueryRowContext(ctx, `
		UPDATE runs SET status = json_set(status, '$.sessionId', ?)
		WHERE id = ? AND json_extract(status, '$.phase') = ?
		AND json_extract(status, '$.sessionId') IS NULL
		RETURNING id
	`, sessionID, runID, models.RunPreparing).Scan(&updatedID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	run, err := s.Get(ctx, runID)
	if err != nil {
		return err
	}
	if run.Status.SessionID != nil && *run.Status.SessionID == sessionID {
		return nil
	}
	return stores.ErrInvalidTransition
}

func (s *Store) RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error {
	var updatedID string
	err := s.db.QueryRowContext(ctx, `
		UPDATE runs SET status = json_set(status, '$.phase', ?, '$.startedAt', ?)
		WHERE id = ? AND json_extract(status, '$.phase') = ?
		AND json_extract(status, '$.sessionId') IS NOT NULL
		RETURNING id
	`, models.RunRunning, startedAt.Format(time.RFC3339Nano), runID, models.RunPreparing).Scan(&updatedID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	run, err := s.Get(ctx, runID)
	if err != nil {
		return err
	}
	if run.Status.Phase == models.RunRunning && run.Status.StartedAt != nil && run.Status.StartedAt.Equal(startedAt) {
		return nil
	}
	return stores.ErrInvalidTransition
}

func (s *Store) MarkAwaitingCredentials(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) {
		setAwaitingCredentials(status, models.RunConditionTrue)
	})
}

func (s *Store) ClearAwaitingCredentials(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) {
		setAwaitingCredentials(status, models.RunConditionFalse)
	})
}

func (s *Store) RecordRunnerLaunched(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) {
		status.RunAttempt++
	})
}

func setAwaitingCredentials(status *models.RunStatus, value models.RunConditionStatus) {
	if condition := models.FindStatusCondition(status.Conditions, models.RunAwaitingCredentials); condition != nil {
		if condition.Status != value {
			condition.LastTransitionTime = time.Now().UTC()
		}
		condition.Status = value
		condition.ObservedRunAttempt = status.RunAttempt
		condition.Reason, condition.Message = credentialConditionDetails(value)
		return
	}
	if value == models.RunConditionTrue {
		reason, message := credentialConditionDetails(value)
		status.Conditions = append(status.Conditions, models.RunCondition{
			Type: models.RunAwaitingCredentials, Status: value,
			ObservedRunAttempt: status.RunAttempt, LastTransitionTime: time.Now().UTC(),
			Reason: reason, Message: message,
		})
	}
}

func credentialConditionDetails(value models.RunConditionStatus) (string, string) {
	if value == models.RunConditionTrue {
		return "CredentialsUnavailable", "Repeat the run assignment with credentials."
	}
	return "CredentialsReceived", "Credentials are available for this run."
}

func (s *Store) updateStatus(ctx context.Context, runID string, change func(*models.RunStatus)) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	run, _, err := get(ctx, tx, runID)
	if err != nil {
		return err
	}
	change(&run.Status)
	encoded, err := json.Marshal(run.Status)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE runs SET status = ? WHERE id = ?`, encoded, runID); err != nil {
		return err
	}
	return tx.Commit()
}

type rowReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func get(ctx context.Context, reader rowReader, runID string) (models.Run, []byte, error) {
	var specJSON []byte
	var statusJSON []byte
	err := reader.QueryRowContext(ctx, `SELECT spec, status FROM runs WHERE id = ?`, runID).Scan(&specJSON, &statusJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Run{}, nil, stores.ErrNotFound
	}
	if err != nil {
		return models.Run{}, nil, err
	}
	var spec models.RunSpec
	if err := json.Unmarshal(specJSON, &spec); err != nil {
		return models.Run{}, nil, fmt.Errorf("decode stored run specification: %w", err)
	}
	var status models.RunStatus
	if err := json.Unmarshal(statusJSON, &status); err != nil {
		return models.Run{}, nil, fmt.Errorf("decode stored run status: %w", err)
	}
	return models.Run{ID: runID, Spec: spec, Status: status}, specJSON, nil
}
