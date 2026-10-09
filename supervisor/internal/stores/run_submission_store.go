package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

type RunSubmissionStore interface {
	Create(ctx context.Context, submission models.RunSubmission) (models.RunSubmission, error)
	Get(ctx context.Context, runID string, runAttempt int) (*models.RunSubmission, error)
}
