package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"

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
