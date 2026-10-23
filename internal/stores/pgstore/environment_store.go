package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EnvironmentStoreSpec struct {
	SessionFactory db.SessionFactory
}

type environmentStore struct {
	sessionFactory db.SessionFactory
}

func NewEnvironmentStore(spec EnvironmentStoreSpec) stores.EnvironmentStore {
	return &environmentStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *environmentStore) Create(ctx context.Context, environment *models.Environment) (*models.Environment, error) {
	database := s.sessionFactory.New(ctx)

	if err := database.Omit(clause.Associations).Create(environment).Error; err != nil {
		return nil, translateDatabaseError("create environment", err)
	}
	return environment, nil
}

func (s *environmentStore) SetCurrentVersion(ctx context.Context, environmentID, versionID string) error {
	database := s.sessionFactory.New(ctx)
	result := database.Model(&models.Environment{}).
		Where("id = ?", environmentID).
		Update("current_version_id", versionID)
	if result.Error != nil {
		return translateDatabaseError("set environment current version", result.Error)
	}
	if result.RowsAffected == 0 {
		return translateDatabaseError("set environment current version", gorm.ErrRecordNotFound)
	}
	return nil
}

func (s *environmentStore) Get(ctx context.Context, id string) (*models.Environment, error) {
	database := s.sessionFactory.New(ctx)

	var environment models.Environment
	err := database.Preload("CurrentVersion").Where("id = ?", id).First(&environment).Error
	if err != nil {
		return nil, translateDatabaseError("get environment", err)
	}

	return &environment, nil
}

func (s *environmentStore) GetPlatformEnvironmentByName(ctx context.Context, name string) (*models.Environment, error) {
	database := s.sessionFactory.New(ctx)

	var environment models.Environment
	err := database.Preload("CurrentVersion").
		Where("project_id IS NULL AND name = ?", name).
		First(&environment).Error
	if err != nil {
		return nil, translateDatabaseError("get platform environment by name", err)
	}

	return &environment, nil
}

func (s *environmentStore) UpsertPlatform(
	ctx context.Context,
	name string,
	description string,
) (*models.Environment, error) {
	database := s.sessionFactory.New(ctx)

	environment := &models.Environment{
		Name:        name,
		Description: description,
	}

	err := database.
		Omit(clause.Associations).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "name"}},
			TargetWhere: clause.Where{
				Exprs: []clause.Expression{
					clause.Expr{SQL: "project_id IS NULL"},
				},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"description",
				"updated_at",
			}),
		}).
		Create(environment).Error
	if err != nil {
		return nil, translateDatabaseError("upsert platform environment", err)
	}

	return s.GetPlatformEnvironmentByName(ctx, name)
}
