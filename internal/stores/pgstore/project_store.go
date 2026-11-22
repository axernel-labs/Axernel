package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type ProjectStoreSpec struct {
	SessionFactory db.SessionFactory
}

type projectStore struct {
	sessionFactory db.SessionFactory
}

func NewProjectStore(spec ProjectStoreSpec) stores.ProjectStore {
	return &projectStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *projectStore) Create(ctx context.Context, project *models.Project) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(project).Error; err != nil {
		return translateDatabaseError("create project", err)
	}
	return nil
}
