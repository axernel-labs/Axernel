package stores

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type CLILoginAttemptStore interface {
	Create(ctx context.Context, attempt models.CLILoginAttempt) error
	GetForUpdate(ctx context.Context, deviceCodeHash string) (*models.CLILoginAttempt, error)
	Delete(ctx context.Context, deviceCodeHash string) error
	RecordApproval(ctx context.Context, userCodeHash string, approval models.CLILoginApproval) error
	RecordDecline(ctx context.Context, userCodeHash string, declinedAt time.Time) error
	DeleteExpired(ctx context.Context, now time.Time) error
}
