package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type SkillBundleVersionStore interface {
	Create(ctx context.Context, version *models.SkillBundleVersion) (*models.SkillBundleVersion, error)
	Get(ctx context.Context, versionID string) (*models.SkillBundleVersion, error)
	GetByVersion(ctx context.Context, bundleID string, versionNumber int) (*models.SkillBundleVersion, error)
	ListForBundle(
		ctx context.Context,
		bundleID string,
		params ListParams,
	) (*PaginatedResult[models.SkillBundleVersion], error)
}
