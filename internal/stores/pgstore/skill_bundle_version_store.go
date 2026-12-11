package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type SkillBundleVersionStoreSpec struct {
	SessionFactory db.SessionFactory
}

type skillBundleVersionStore struct {
	sessionFactory db.SessionFactory
}

func NewSkillBundleVersionStore(spec SkillBundleVersionStoreSpec) stores.SkillBundleVersionStore {
	return &skillBundleVersionStore{sessionFactory: spec.SessionFactory}
}

func (s *skillBundleVersionStore) Create(
	ctx context.Context,
	version *models.SkillBundleVersion,
) (*models.SkillBundleVersion, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(version).Error; err != nil {
		return nil, translateDatabaseError("create skill bundle version", err)
	}

	return version, nil
}

func (s *skillBundleVersionStore) Get(
	ctx context.Context,
	versionID string,
) (*models.SkillBundleVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.SkillBundleVersion
	err := database.
		Where("id = ?", versionID).
		First(&version).
		Error
	if err != nil {
		return nil, translateDatabaseError("get skill bundle version", err)
	}

	return &version, nil
}

func (s *skillBundleVersionStore) GetByVersion(
	ctx context.Context,
	bundleID string,
	versionNumber int,
) (*models.SkillBundleVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.SkillBundleVersion
	err := database.
		Where("skill_bundle_id = ?", bundleID).
		Where("version = ?", versionNumber).
		First(&version).
		Error
	if err != nil {
		return nil, translateDatabaseError("get skill bundle version", err)
	}

	return &version, nil
}

func (s *skillBundleVersionStore) ListForBundle(
	ctx context.Context,
	bundleID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.SkillBundleVersion], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.SkillBundleVersion{}).
		Where("skill_bundle_id = ?", bundleID).
		Order("version ASC")

	return paginate[models.SkillBundleVersion](query, params)
}
