package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type OrganisationSecretStore interface {
	Create(ctx context.Context, secret *models.OrganisationSecret) error
	Get(ctx context.Context, id string) (*models.OrganisationSecret, error)
	UpdateData(ctx context.Context, secretID string, encryptedData []byte, keys models.SecretKeys) error
	Delete(ctx context.Context, secretID string) error
}
