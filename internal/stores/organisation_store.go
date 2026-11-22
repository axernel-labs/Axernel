package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type OrganisationStore interface {
	Create(ctx context.Context, organisation *models.Organisation) error
}
