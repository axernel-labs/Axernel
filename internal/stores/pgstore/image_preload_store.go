package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ImagePreloadStoreSpec struct {
	SessionFactory db.SessionFactory
}

type imagePreloadStore struct {
	sessionFactory db.SessionFactory
}

func NewImagePreloadStore(spec ImagePreloadStoreSpec) stores.ImagePreloadStore {
	return &imagePreloadStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *imagePreloadStore) Ensure(
	ctx context.Context,
	providerID, image string,
) (*models.ImagePreload, error) {
	database := s.sessionFactory.New(ctx)
	preload := &models.ImagePreload{
		ProviderID: providerID,
		Image:      image,
	}

	err := database.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "provider_id"},
			{Name: "image"},
		},
		DoNothing: true,
	}).Create(preload).Error
	if err != nil {
		return nil, translateDatabaseError("ensure image preload", err)
	}

	var saved models.ImagePreload
	err = database.Where("provider_id = ? AND image = ?", providerID, image).First(&saved).Error
	if err != nil {
		return nil, translateDatabaseError("get ensured image preload", err)
	}

	return &saved, nil
}

func (s *imagePreloadStore) Get(ctx context.Context, id string) (*models.ImagePreload, error) {
	database := s.sessionFactory.New(ctx)

	var preload models.ImagePreload
	err := database.Where("id = ?", id).First(&preload).Error
	if err != nil {
		return nil, translateDatabaseError("get image preload", err)
	}

	return &preload, nil
}

func (s *imagePreloadStore) UpdateStatus(
	ctx context.Context,
	id string,
	status models.ImagePreloadStatus,
) error {
	database := s.sessionFactory.New(ctx)

	result := database.Model(&models.ImagePreload{}).
		Where("id = ?", id).
		Select("Status").
		Updates(&models.ImagePreload{Status: status})
	if result.Error != nil {
		return translateDatabaseError("update image preload status", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update image preload status", gorm.ErrRecordNotFound)
	}

	return nil
}

func (s *imagePreloadStore) ListTargets(
	ctx context.Context,
) ([]stores.ImagePreloadTarget, error) {
	return s.listTargets(ctx, nil)
}

func (s *imagePreloadStore) ListTargetsForEnvironment(
	ctx context.Context,
	environmentID string,
) ([]stores.ImagePreloadTarget, error) {
	return s.listTargets(ctx, &environmentID)
}

func (s *imagePreloadStore) listTargets(
	ctx context.Context,
	environmentID *string,
) ([]stores.ImagePreloadTarget, error) {
	query := s.sessionFactory.New(ctx).
		Table("environments").
		Select(`
			DISTINCT
				providers.id AS provider_id,
				versions.spec->>'image' AS image
		`).
		Joins(`
			JOIN environment_versions AS versions
				ON versions.id = environments.current_version_id
		`).
		Joins(`
			LEFT JOIN projects
				ON projects.id = environments.project_id
		`).
		Joins(`
			JOIN compute_providers AS providers
				ON (
					providers.org_id IS NULL
					OR environments.project_id IS NULL
					OR providers.org_id = projects.org_id
				)
		`).
		Where("providers.preload_images = ?", true).
		Where("providers.deletion_timestamp IS NULL")

	if environmentID != nil {
		query = query.Where("environments.id = ?", *environmentID)
	}

	targets := make([]stores.ImagePreloadTarget, 0)
	err := query.Order("provider_id, image").Scan(&targets).Error
	if err != nil {
		return nil, translateDatabaseError("list image preload targets", err)
	}

	return targets, nil
}
