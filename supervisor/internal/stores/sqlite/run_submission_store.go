package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type RunSubmissionStore struct {
	db *sql.DB
}

var _ stores.RunSubmissionStore = (*RunSubmissionStore)(nil)

func NewRunSubmissionStore(store *Store) *RunSubmissionStore {
	return &RunSubmissionStore{db: store.db}
}

func (s *RunSubmissionStore) Create(ctx context.Context, submission models.RunSubmission) (models.RunSubmission, error) {
	encoded, err := json.Marshal(submission.Submission)
	if err != nil {
		return models.RunSubmission{}, err
	}
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO run_submissions (run_id, run_attempt, submission)
		VALUES (?, ?, ?)
		RETURNING id
	`, submission.RunID, submission.RunAttempt, encoded).Scan(&submission.ID)
	if err != nil {
		return models.RunSubmission{}, err
	}
	return submission, nil
}

// Get returns nil when the execution has no accepted submission.
func (s *RunSubmissionStore) Get(ctx context.Context, runID string, runAttempt int) (*models.RunSubmission, error) {
	var submission models.RunSubmission
	var encoded []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT id, run_id, run_attempt, submission
		FROM run_submissions
		WHERE run_id = ? AND run_attempt = ?
	`, runID, runAttempt).Scan(&submission.ID, &submission.RunID, &submission.RunAttempt, &encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &submission.Submission); err != nil {
		return nil, err
	}
	return &submission, nil
}
