package sqlite

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// AppendEvent keeps the existing observer wired while its event store is extracted.
func (s *Store) AppendEvent(ctx context.Context, record models.RunnerEventRecord) error {
	return NewRunEventStore(s).AppendEvent(ctx, record)
}

// AppendAudit keeps the existing observer wired while its audit store is extracted.
func (s *Store) AppendAudit(ctx context.Context, record models.RunnerAuditRecord) error {
	return NewRunAuditStore(s).AppendAudit(ctx, record)
}
