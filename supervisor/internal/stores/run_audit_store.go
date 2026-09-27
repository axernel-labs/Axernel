package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

// RunAuditStore owns the runner audit records saved for each run.
type RunAuditStore interface {
	AppendAudit(context.Context, models.RunnerAuditRecord) error
}
