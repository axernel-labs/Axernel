package stores

import (
	"context"
	"errors"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

var ErrNotFound = errors.New("run not found")
var ErrConflict = errors.New("run already has a different specification")

type RunStore interface {
	Create(ctx context.Context, run models.Run) (models.Run, bool, error)
	Get(ctx context.Context, runID string) (models.Run, error)
	ListActiveIDs(ctx context.Context) ([]string, error)
}
