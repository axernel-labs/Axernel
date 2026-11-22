package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type UserStore interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
}
