package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const skillBundlesTable = "skill_bundles"

type SkillBundleStoreSpec struct {
	SessionFactory db.SessionFactory
}

type skillBundleStore struct {
	sessionFactory db.SessionFactory
}

func NewSkillBundleStore(spec SkillBundleStoreSpec) stores.SkillBundleStore {
	return &skillBundleStore{sessionFactory: spec.SessionFactory}
}

func (s *skillBundleStore) Create(
	ctx context.Context,
	bundle *models.SkillBundle,
) (*models.SkillBundle, error) {
	database := s.sessionFactory.New(ctx)

	err := database.
		Omit(clause.Associations).
		Create(bundle).
		Error
	if err != nil {
		return nil, translateDatabaseError("create skill bundle", err)
	}

	return bundle, nil
}

func (s *skillBundleStore) Get(ctx context.Context, bundleID string) (*models.SkillBundle, error) {
	database := s.sessionFactory.New(ctx)

	var bundle models.SkillBundle
	err := database.
		Preload("CurrentVersion").
		Where("id = ?", bundleID).
		First(&bundle).
		Error
	if err != nil {
		return nil, translateDatabaseError("get skill bundle", err)
	}

	return &bundle, nil
}

func (s *skillBundleStore) GetForUpdate(ctx context.Context, bundleID string) (*models.SkillBundle, error) {
	database := s.sessionFactory.New(ctx)

	var bundle models.SkillBundle
	err := database.
		Clauses(clause.Locking{Strength: rowLockStrengthUpdate}).
		Preload("CurrentVersion").
		Where("id = ?", bundleID).
		First(&bundle).
		Error
	if err != nil {
		return nil, translateDatabaseError("lock skill bundle", err)
	}

	return &bundle, nil
}

func (s *skillBundleStore) GetByName(
	ctx context.Context,
	orgID string,
	name string,
) (*models.SkillBundle, error) {
	database := s.sessionFactory.New(ctx)

	var bundle models.SkillBundle
	err := database.
		Preload("CurrentVersion").
		Where("org_id = ? AND name = ?", orgID, name).
		First(&bundle).
		Error
	if err != nil {
		return nil, translateDatabaseError("get skill bundle by name", err)
	}

	return &bundle, nil
}

func (s *skillBundleStore) List(
	ctx context.Context,
	orgID string,
	access auth.ResourceAccess,
	params stores.ListParams,
) (*stores.PaginatedResult[models.SkillBundle], error) {
	database := s.sessionFactory.New(ctx)

	query := database.
		Model(&models.SkillBundle{}).
		Preload("CurrentVersion").
		Where("org_id = ?", orgID).
		Order("created_at ASC, id ASC")

	query = applyResourceAccess(
		query,
		clause.Column{
			Table: skillBundlesTable,
			Name:  resourceIDColumn,
		},
		access,
	)

	return paginate[models.SkillBundle](query, params)
}

func (s *skillBundleStore) SetCurrentVersion(
	ctx context.Context,
	bundleID string,
	versionID string,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(&models.SkillBundle{}).
		Where("id = ?", bundleID).
		Update("current_version_id", versionID)
	if result.Error != nil {
		return translateDatabaseError("set skill bundle current version", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set skill bundle current version", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *skillBundleStore) Update(
	ctx context.Context,
	bundle *models.SkillBundle,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.
		Model(bundle).
		Select("Description", "CurrentVersionID").
		Updates(bundle)
	if result.Error != nil {
		return translateDatabaseError("update skill bundle", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update skill bundle", gorm.ErrRecordNotFound)
	}

	return nil
}
