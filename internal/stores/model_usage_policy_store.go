package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type ModelUsagePolicyStore interface {
	ListUnsynchronizedIDs(ctx context.Context) ([]string, error)
	Create(ctx context.Context, policy *models.ModelUsagePolicy) error
	UpdateLimitsAndStatus(ctx context.Context, policy *models.ModelUsagePolicy) error
	Get(ctx context.Context, policyID string) (*models.ModelUsagePolicy, error)
	GetForOrganisation(ctx context.Context, orgID string) (*models.ModelUsagePolicy, error)
	RecordGatewaySyncStatus(
		ctx context.Context,
		policyID string,
		generation int64,
		status models.ModelUsagePolicyStatus,
	) (bool, error)
}
