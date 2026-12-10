package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type UserStore interface {
	Create(ctx context.Context, user *models.User) error
	Get(ctx context.Context, id string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByEmailInOrganisation(ctx context.Context, organisationID, email string) (*models.User, error)
	UpdatePasswordHash(ctx context.Context, id, passwordHash string) error
}
