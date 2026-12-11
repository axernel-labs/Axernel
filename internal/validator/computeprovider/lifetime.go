package computeprovider

import (
	"fmt"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
)

func ValidateLifetime(providerType models.ComputeProviderType, maxLifetimeMinutes *int32) error {
	if providerType == models.ComputeProviderModal && maxLifetimeMinutes != nil &&
		*maxLifetimeMinutes > models.ModalMaxLifetimeMinutes {
		return apperrors.InvalidRequest(
			fmt.Sprintf("Modal sandboxes run at most %d minutes.", models.ModalMaxLifetimeMinutes),
		)
	}
	return nil
}
