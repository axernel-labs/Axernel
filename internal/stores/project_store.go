package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ProjectStore interface {
	Create(ctx context.Context, project *models.Project) error
}
