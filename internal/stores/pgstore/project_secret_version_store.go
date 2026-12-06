package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type ProjectSecretVersionStoreSpec struct {
	SessionFactory db.SessionFactory
}

type projectSecretVersionStore struct {
	sessionFactory db.SessionFactory
}

func NewProjectSecretVersionStore(spec ProjectSecretVersionStoreSpec) stores.ProjectSecretVersionStore {
	return &projectSecretVersionStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *projectSecretVersionStore) Create(
	ctx context.Context,
	version *models.ProjectSecretVersion,
) (*models.ProjectSecretVersion, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(version).Error; err != nil {
		return nil, translateDatabaseError("create project secret version", err)
	}
	return version, nil
}

func (s *projectSecretVersionStore) Get(ctx context.Context, id string) (*models.ProjectSecretVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.ProjectSecretVersion
	err := database.Where("id = ?", id).First(&version).Error
	if err != nil {
		return nil, translateDatabaseError("get project secret version", err)
	}
	return &version, nil
}

func (s *projectSecretVersionStore) GetByVersion(
	ctx context.Context,
	secretID string,
	versionNumber int,
) (*models.ProjectSecretVersion, error) {
	database := s.sessionFactory.New(ctx)

	var version models.ProjectSecretVersion
	err := database.
		Where("project_secret_id = ?", secretID).
		Where("version = ?", versionNumber).
		First(&version).
		Error
	if err != nil {
		return nil, translateDatabaseError("get project secret version", err)
	}
	return &version, nil
}

func (s *projectSecretVersionStore) ListForSecret(
	ctx context.Context,
	secretID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ProjectSecretVersion], error) {
	database := s.sessionFactory.New(ctx)
	query := database.
		Model(&models.ProjectSecretVersion{}).
		Where("project_secret_id = ?", secretID).
		Order("version ASC")

	return paginate[models.ProjectSecretVersion](query, params)
}
