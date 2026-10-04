package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// RunAuditStore owns the runner audit records saved for each run.
type RunAuditStore interface {
	ListAfter(ctx context.Context, runID string, afterID int64, limit int) ([]models.RunAuditRow, error)
	AppendAudit(context.Context, models.RunnerAuditRecord) error
}
