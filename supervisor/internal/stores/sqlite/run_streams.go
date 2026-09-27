package sqlite

import (
	"context"
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// AppendEvent stores the complete JSON of the decoded progress, tool-completed,
// or execution-finished event in run_events.record.
func (s *Store) AppendEvent(ctx context.Context, record models.RunnerEventRecord) error {
	encoded, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO run_events (run_id, record) VALUES (?, ?)`,
		record.Envelope().RunID, encoded)
	return err
}

// AppendAudit saves one validated tool audit record from the runner's audit pipe.
func (s *Store) AppendAudit(ctx context.Context, record models.RunnerAuditRecord) error {
	encoded, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO run_audit (run_id, record) VALUES (?, ?)`,
		record.RunID, encoded)
	return err
}
