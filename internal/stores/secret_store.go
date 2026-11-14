package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type SecretStore interface {
	Create(ctx context.Context, secret *models.Secret) error
	Get(ctx context.Context, id string) (*models.Secret, error)
	UpdateData(ctx context.Context, secretID string, encryptedData []byte, keys models.SecretKeys) error
	Delete(ctx context.Context, secretID string) error
}
