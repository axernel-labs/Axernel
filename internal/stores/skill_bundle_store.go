package stores

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type SkillBundleStore interface {
	Update(ctx context.Context, bundle *models.SkillBundle) error
	Create(ctx context.Context, bundle *models.SkillBundle) (*models.SkillBundle, error)
	Get(ctx context.Context, bundleID string) (*models.SkillBundle, error)
	GetForUpdate(ctx context.Context, bundleID string) (*models.SkillBundle, error)
	GetByName(ctx context.Context, orgID string, name string) (*models.SkillBundle, error)
	List(
		ctx context.Context,
		orgID string,
		access auth.ResourceAccess,
		params ListParams,
	) (*PaginatedResult[models.SkillBundle], error)
	SetCurrentVersion(
		ctx context.Context,
		bundleID string,
		versionID string,
	) error
}
