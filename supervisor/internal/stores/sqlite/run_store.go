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

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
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
		`CREATE TABLE IF NOT EXISTS run_submissions (
			id INTEGER PRIMARY KEY,
			run_id TEXT NOT NULL REFERENCES runs(id),
			run_attempt INTEGER NOT NULL,
			submission BLOB NOT NULL,
			UNIQUE (run_id, run_attempt)
		)`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("initialize run records: %w", err)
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

// ListUnfinishedRunIDs returns runs that still need reconciliation.
func (s *Store) ListUnfinishedRunIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id FROM runs
		WHERE NOT EXISTS (
			SELECT 1 FROM json_each(runs.status, '$.conditions') AS condition
			WHERE json_extract(condition.value, '$.type') = ?
			AND json_extract(condition.value, '$.status') = ?
			AND json_extract(condition.value, '$.observedRunAttempt') = json_extract(runs.status, '$.runAttempt')
		)
		ORDER BY id
	`, models.RunCompletedCondition, models.RunConditionTrue)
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

func (s *Store) RecordSessionID(ctx context.Context, runID, sessionID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		status.SessionID = &sessionID
		return nil
	})
}

func (s *Store) RecordExecutionStarted(ctx context.Context, runID string, startedAt time.Time) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		status.StartedAt = &startedAt
		models.SetStatusCondition(&status.Conditions, models.RunCondition{
			Type:               models.RunExecutionStartedCondition,
			Status:             models.RunConditionTrue,
			ObservedRunAttempt: status.RunAttempt,
			LastTransitionTime: startedAt,
			Reason:             string(models.RunExecutionStartedCondition),
			Message:            "The runner reported execution.started.",
		})
		return nil
	})
}

func (s *Store) RecordExecutionCompleted(
	ctx context.Context,
	runID string,
	runAttempt int,
) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		if status.CancellationRequestedAt != nil {
			return stores.ErrCancellationRequested
		}

		models.SetStatusCondition(&status.Conditions, models.RunCondition{
			Type:               models.RunExecutionCompletedCondition,
			Status:             models.RunConditionTrue,
			ObservedRunAttempt: runAttempt,
			LastTransitionTime: time.Now().UTC(),
			Reason:             "AcceptedSubmissionVerified",
			Message:            "Runner stopped and its accepted submission was verified.",
		})
		return nil
	})
}

func (s *Store) RecordFailure(ctx context.Context, runID string, runAttempt int, failure models.RunFailure) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		if status.CancellationRequestedAt != nil {
			return stores.ErrCancellationRequested
		}

		status.Failure = &failure
		models.SetStatusCondition(&status.Conditions, models.RunCondition{
			Type:               models.RunFailedCondition,
			Status:             models.RunConditionTrue,
			ObservedRunAttempt: runAttempt,
			LastTransitionTime: time.Now().UTC(),
			Reason:             string(failure.Code),
			Message:            failure.Message,
		})
		return nil
	})
}

func (s *Store) RecordCredentialsUnavailable(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		setAwaitingCredentials(status, models.RunConditionTrue)
		return nil
	})
}

func (s *Store) RecordCredentialsAvailable(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		setAwaitingCredentials(status, models.RunConditionFalse)
		return nil
	})
}

func (s *Store) IncrementSubmissionAttempts(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		status.SubmissionAttempts++
		return nil
	})
}

func (s *Store) RecordCancellationRequested(
	ctx context.Context,
	runID string,
	requestedAt time.Time,
) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		if status.CancellationRequestedAt != nil {
			return nil
		}

		if status.IsConditionTrue(models.RunCompletedCondition) {
			return nil
		}

		if status.IsConditionTrue(models.RunExecutionCompletedCondition) {
			return nil
		}

		if status.IsConditionTrue(models.RunFailedCondition) {
			return nil
		}

		status.CancellationRequestedAt = &requestedAt
		return nil
	})
}

func (s *Store) IncrementRunAttempt(ctx context.Context, runID string) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		if status.CancellationRequestedAt != nil {
			return stores.ErrCancellationRequested
		}

		status.RunAttempt++
		status.SubmissionAttempts = 0
		return nil
	})
}

func setAwaitingCredentials(status *models.RunStatus, value models.RunConditionStatus) {
	reason, message := credentialConditionDetails(value)
	models.SetStatusCondition(&status.Conditions, models.RunCondition{
		Type:               models.RunAwaitingCredentialsCondition,
		Status:             value,
		ObservedRunAttempt: status.RunAttempt,
		LastTransitionTime: time.Now().UTC(),
		Reason:             reason,
		Message:            message,
	})
}

func credentialConditionDetails(value models.RunConditionStatus) (string, string) {
	if value == models.RunConditionTrue {
		return "CredentialsUnavailable", "Repeat the run assignment with credentials."
	}
	return "CredentialsReceived", "Credentials are available for this run."
}

func (s *Store) updateStatus(ctx context.Context, runID string, change func(*models.RunStatus) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	run, _, err := get(ctx, tx, runID)
	if err != nil {
		return err
	}
	if err := change(&run.Status); err != nil {
		return err
	}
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

func (s *Store) UpdateStatus(ctx context.Context, runID string, update models.RunStatusUpdate) error {
	return s.updateStatus(ctx, runID, func(status *models.RunStatus) error {
		if status.CancellationRequestedAt != nil {
			if update.Failure != nil {
				return stores.ErrCancellationRequested
			}
			for _, condition := range update.Conditions {
				if condition.Type == models.RunFailedCondition && condition.Status == models.RunConditionTrue {
					return stores.ErrCancellationRequested
				}
			}
		}

		for _, condition := range update.Conditions {
			models.SetStatusCondition(&status.Conditions, condition)
		}
		if update.Failure != nil {
			status.Failure = update.Failure
		}
		if update.Checkpoint != nil {
			status.Checkpoint = update.Checkpoint
		}
		return nil
	})
}
