package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

// RunAuditStore uses the same database connection as the run store.
type RunAuditStore struct {
	db *sql.DB
}

var _ stores.RunAuditStore = (*RunAuditStore)(nil)

func NewRunAuditStore(store *Store) *RunAuditStore {
	return &RunAuditStore{db: store.db}
}

func (s *RunAuditStore) AppendAudit(ctx context.Context, record models.RunnerAuditRecord) error {
	encoded, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO run_audit (run_id, record) VALUES (?, ?)`,
		record.RunID, encoded)
	return err
}

func (s *RunAuditStore) ListAfter(ctx context.Context, runID string, afterID int64, limit int) ([]models.RunAuditRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, record
		FROM run_audit
		WHERE run_id = ? AND id > ?
		ORDER BY id
		LIMIT ?
	`, runID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	audits := make([]models.RunAuditRow, 0)
	for rows.Next() {
		var record models.RunAuditRow
		var encoded []byte
		if err := rows.Scan(&record.ID, &encoded); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(encoded, &record.Record); err != nil {
			return nil, fmt.Errorf("decode saved audit record %d: %w", record.ID, err)
		}
		audits = append(audits, record)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return audits, nil
}
