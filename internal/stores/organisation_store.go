package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type OrganisationStore interface {
	Create(ctx context.Context, organisation *models.Organisation) error
	Get(ctx context.Context, id string) (*models.Organisation, error)
	GetForUpdate(ctx context.Context, id string) (*models.Organisation, error)
}
