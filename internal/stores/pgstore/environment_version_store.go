package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type EnvironmentVersionStoreSpec struct {
	SessionFactory db.SessionFactory
}

type environmentVersionStore struct {
	sessionFactory db.SessionFactory
}

func NewEnvironmentVersionStore(spec EnvironmentVersionStoreSpec) stores.EnvironmentVersionStore {
	return &environmentVersionStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *environmentVersionStore) Create(
	ctx context.Context,
	version *models.EnvironmentVersion,
) (*models.EnvironmentVersion, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(version).Error; err != nil {
		return nil, translateDatabaseError("create environment version", err)
	}

	return version, nil
}

func (s *environmentVersionStore) Get(ctx context.Context, id string) (*models.EnvironmentVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.EnvironmentVersion
	err := database.Where("id = ?", id).First(&version).Error
	if err != nil {
		return nil, translateDatabaseError("get environment version", err)
	}

	return &version, nil
}

func (s *environmentVersionStore) GetAvailableForProject(
	ctx context.Context,
	projectID, versionID string,
) (*models.EnvironmentVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.EnvironmentVersion
	err := database.
		Select("environment_versions.*").
		Joins("JOIN environments ON environments.id = environment_versions.environment_id").
		Where("environment_versions.id = ?", versionID).
		Where(
			"(environments.project_id IS NULL OR environments.project_id = ?)",
			projectID,
		).
		First(&version).Error
	if err != nil {
		return nil, translateDatabaseError("get available environment version", err)
	}

	return &version, nil
}

func (s *environmentVersionStore) ListForEnvironment(
	ctx context.Context,
	environmentID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.EnvironmentVersion], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.EnvironmentVersion{}).
		Where("environment_id = ?", environmentID).
		Order("version ASC")

	return paginate[models.EnvironmentVersion](query, params)
}
