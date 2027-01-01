package pgstore

import (
	"context"

	"github.com/axernel-labs/axernel/internal/db"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"gorm.io/gorm"
)

type ArtifactStoreSpec struct {
	SessionFactory db.SessionFactory
}

type artifactStore struct {
	sessionFactory db.SessionFactory
}

func NewArtifactStore(spec ArtifactStoreSpec) stores.ArtifactStore {
	return &artifactStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *artifactStore) Create(
	ctx context.Context,
	artifact *models.Artifact,
) (*models.Artifact, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Create(artifact).Error; err != nil {
		return nil, translateDatabaseError("create artifact", err)
	}

	return artifact, nil
}

func (s *artifactStore) Get(
	ctx context.Context,
	artifactID string,
) (*models.Artifact, error) {
	database := s.sessionFactory.New(ctx)

	var artifact models.Artifact
	err := database.
		Where("id = ?", artifactID).
		First(&artifact).
		Error
	if err != nil {
		return nil, translateDatabaseError("get artifact", err)
	}

	return &artifact, nil
}

func (s *artifactStore) ListByRunAndIDs(
	ctx context.Context,
	runID string,
	artifactIDs []string,
) ([]models.Artifact, error) {
	database := s.sessionFactory.New(ctx)
	var artifacts []models.Artifact
	err := database.
		Where("run_id = ? AND id IN ?", runID, artifactIDs).
		Order("relative_path").
		Find(&artifacts).Error
	if err != nil {
		return nil, translateDatabaseError("list run artifacts", err)
	}
	return artifacts, nil
}

func (s *artifactStore) GetByRunAndName(
	ctx context.Context,
	runID string,
	name string,
) (*models.Artifact, error) {
	database := s.sessionFactory.New(ctx)

	var artifact models.Artifact
	err := database.
		Where("run_id = ? AND name = ?", runID, name).
		First(&artifact).
		Error
	if err != nil {
		return nil, translateDatabaseError("get artifact by run and name", err)
	}

	return &artifact, nil
}

func (s *artifactStore) SetStorageKey(ctx context.Context, artifactID string, storageKey string) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.Artifact{}).
		Where("id = ?", artifactID).
		Update("storage_key", storageKey)
	if result.Error != nil {
		return translateDatabaseError("set artifact storage key", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set artifact storage key", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *artifactStore) UpdateStatus(ctx context.Context, artifactID string, status models.ArtifactStatus) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.Artifact{}).
		Where("id = ?", artifactID).
		Select("Status").
		Updates(&models.Artifact{Status: status})
	if result.Error != nil {
		return translateDatabaseError("update artifact status", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("update artifact status", gorm.ErrRecordNotFound)
	}
	return nil
}
